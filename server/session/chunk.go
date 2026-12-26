package session

import (
	"bytes"

	"github.com/cespare/xxhash/v2"
	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/df-mc/dragonfly/server/world/chunk"
	"github.com/sandertv/gophertunnel/minecraft/nbt"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

// subChunkRequests is set to true to enable the sub-chunk request system. This can (likely) cause unexpected issues,
// but also solves issues with block entities such as item frames and lecterns as of v1.19.10.
const subChunkRequests = true

// Above this threshold, send terrain inline until the client acknowledges pending blobs.
const pendingBlobThreshold = 4096

// ViewChunk ...
func (s *Session) ViewChunk(pos world.ChunkPos, dim world.Dimension, blockEntities map[cube.Pos]world.Block, c *chunk.Chunk) {
	if !subChunkRequests {
		if s.conn.ClientCacheEnabled() {
			s.sendBlobHashes(pos, dim, c, blockEntities)
		} else {
			s.sendNetworkChunk(pos, dim, c, blockEntities)
		}
		return
	}

	biomes := chunk.EncodeBiomes(c, chunk.NetworkEncoding)
	count, limit := chunk.RequestModeLevelChunk(c)
	pk := &packet.LevelChunk{
		Dimension:     s.dimensionID(dim),
		SubChunkCount: count,
		Position:      protocol.ChunkPos(pos),
		SubChunkLimit: limit,
	}
	if hash, ok := s.trackBlob(biomes); ok {
		pk.CacheEnabled = true
		pk.BlobHashes = []uint64{hash}
		pk.RawPayload = []byte{0}
	} else {
		pk.RawPayload = append(biomes, 0)
	}
	s.writePacket(pk)
}

// ViewSubChunks ...
func (s *Session) ViewSubChunks(centre world.SubChunkPos, offsets []protocol.SubChunkOffset, tx *world.Tx) {
	r := tx.Range()

	entries := make([]protocol.SubChunkEntry, 0, len(offsets))
	transaction := make(map[uint64]struct{})
	heightMaps := make(map[*chunk.Chunk]chunk.SubChunkHeightMaps)
	for _, offset := range offsets {
		ind := int16(centre.Y()) + int16(offset[1]) - int16(r[0])>>4
		if ind < 0 || ind > int16(r.Height()>>4) {
			entries = append(entries, protocol.SubChunkEntry{Result: protocol.SubChunkResultIndexOutOfBounds, Offset: offset})
			continue
		}
		col, ok := s.chunkLoader.Chunk(world.ChunkPos{
			centre.X() + int32(offset[0]),
			centre.Z() + int32(offset[2]),
		})
		if !ok {
			entries = append(entries, protocol.SubChunkEntry{Result: protocol.SubChunkResultChunkNotFound, Offset: offset})
			continue
		}
		maps, ok := heightMaps[col.Chunk]
		if !ok {
			maps = chunk.NewSubChunkHeightMaps(col.Chunk)
			heightMaps[col.Chunk] = maps
		}
		entries = append(entries, s.subChunkEntry(offset, ind, col, maps, transaction))
	}
	if s.conn.ClientCacheEnabled() && len(transaction) > 0 {
		s.blobMu.Lock()
		s.openChunkTransactions = append(s.openChunkTransactions, transaction)
		s.blobMu.Unlock()
	}
	dim, _ := world.DimensionID(tx.World().Dimension())
	s.writePacket(&packet.SubChunk{
		Dimension:       int32(dim),
		Position:        protocol.SubChunkPos(centre),
		CacheEnabled:    s.conn.ClientCacheEnabled(),
		SubChunkEntries: entries,
	})
}

// subChunkEntry builds one response using the column’s prepared surface summary.
func (s *Session) subChunkEntry(
	offset protocol.SubChunkOffset, ind int16, col *world.Column, heightMaps chunk.SubChunkHeightMaps,
	transaction map[uint64]struct{},
) protocol.SubChunkEntry {
	sub := col.Sub()[ind]
	if sub.Empty() {
		return heightMaps.Entry(ind, offset, nil, nil)
	}

	serialisedSubChunk := chunk.EncodeSubChunk(col.Chunk, chunk.NetworkEncoding, int(ind))

	entities := make([]chunk.BlockEntity, 0, len(col.BlockEntities))
	for pos, b := range col.BlockEntities {
		if n, ok := b.(world.NBTer); ok && col.SubIndex(int16(pos.Y())) == ind {
			entities = append(entities, chunk.BlockEntity{Pos: pos, Data: n.EncodeNBT()})
		}
	}
	blockEntityData, err := chunk.EncodeBlockEntities(entities)
	if err != nil {
		s.conf.Log.Error("encode sub-chunk block entities", "ind", ind, "err", err)
	}

	entry := heightMaps.Entry(ind, offset, serialisedSubChunk, blockEntityData)
	if hash, ok := s.trackBlob(serialisedSubChunk); ok {
		transaction[hash] = struct{}{}
		entry.BlobHash = protocol.Option(hash)
		entry.RawPayload = protocol.Option(blockEntityData)
	}
	return entry
}

// dimensionID returns the dimension ID of the world that the session is in.
func (s *Session) dimensionID(dim world.Dimension) int32 {
	d, _ := world.DimensionID(dim)
	return int32(d)
}

// sendBlobHashes sends chunk blob hashes of the data of the chunk and stores the data in a map of blobs. Only
// data that the client doesn't yet have will be sent over the network.
func (s *Session) sendBlobHashes(pos world.ChunkPos, dim world.Dimension, c *chunk.Chunk, blockEntities map[cube.Pos]world.Block) {
	var (
		data   = chunk.Encode(c, chunk.NetworkEncoding)
		count  = uint32(len(data.SubChunks))
		blobs  = append(data.SubChunks, data.Biomes)
		hashes = make([]uint64, len(blobs))
		m      = make(map[uint64]struct{}, len(blobs))
	)
	for i, blob := range blobs {
		h := xxhash.Sum64(blob)
		hashes[i], m[h] = h, struct{}{}
	}

	s.blobMu.Lock()
	if len(s.blobs) > pendingBlobThreshold {
		s.blobMu.Unlock()
		s.sendNetworkChunk(pos, dim, c, blockEntities)
		return
	}
	s.openChunkTransactions = append(s.openChunkTransactions, m)
	for i := range hashes {
		s.blobs[hashes[i]] = blobs[i]
	}
	s.blobMu.Unlock()

	// Length of 1 byte for the border block count.
	raw := bytes.NewBuffer(make([]byte, 1, 32))
	enc := nbt.NewEncoderWithEncoding(raw, nbt.NetworkLittleEndian)
	for bp, b := range blockEntities {
		if n, ok := b.(world.NBTer); ok {
			d := n.EncodeNBT()
			d["x"], d["y"], d["z"] = int32(bp[0]), int32(bp[1]), int32(bp[2])
			_ = enc.Encode(d)
		}
	}

	s.writePacket(&packet.LevelChunk{
		Dimension:     s.dimensionID(dim),
		Position:      protocol.ChunkPos{pos.X(), pos.Z()},
		SubChunkCount: count,
		CacheEnabled:  true,
		BlobHashes:    hashes,
		RawPayload:    raw.Bytes(),
	})
}

// sendNetworkChunk sends a network encoded chunk to the client.
func (s *Session) sendNetworkChunk(pos world.ChunkPos, dim world.Dimension, c *chunk.Chunk, blockEntities map[cube.Pos]world.Block) {
	data := chunk.Encode(c, chunk.NetworkEncoding)

	entities := make([]chunk.BlockEntity, 0, len(blockEntities))
	for bp, b := range blockEntities {
		if n, ok := b.(world.NBTer); ok {
			entities = append(entities, chunk.BlockEntity{Pos: bp, Data: n.EncodeNBT()})
		}
	}
	raw, err := chunk.EncodeLevelChunkPayload(data, entities)
	if err != nil {
		s.conf.Log.Error("encode level chunk payload", "pos", pos, "err", err)
		return
	}

	s.writePacket(&packet.LevelChunk{
		Dimension:     s.dimensionID(dim),
		Position:      protocol.ChunkPos{pos.X(), pos.Z()},
		SubChunkCount: uint32(len(data.SubChunks)),
		RawPayload:    raw,
	})
}

// trackBlob returns the hash to advertise, or false if the payload must travel inline.
func (s *Session) trackBlob(blob []byte) (uint64, bool) {
	if !s.conn.ClientCacheEnabled() {
		return 0, false
	}
	hash := xxhash.Sum64(blob)
	s.blobMu.Lock()
	defer s.blobMu.Unlock()
	if len(s.blobs) > pendingBlobThreshold {
		return 0, false
	}
	s.blobs[hash] = blob
	return hash, true
}
