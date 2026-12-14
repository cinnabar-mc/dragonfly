package form

import (
	"testing"

	"github.com/df-mc/dragonfly/server/world"
)

type testSubmittable struct {
	Label   Label
	Toggles []Toggle
	Extra   []Element
	Input   Input
	got     chan testSubmittable
}

func (s testSubmittable) Submit(Submitter, *world.Tx) { s.got <- s }

func (s testSubmittable) Close(Submitter, *world.Tx) { close(s.got) }

func newTestForm() (Custom, chan testSubmittable) {
	got := make(chan testSubmittable, 1)
	return New(testSubmittable{
		Label:   NewLabel("label"),
		Toggles: []Toggle{NewToggle("a", false), NewToggle("b", true)},
		Extra:   []Element{NewDropdown("dropdown", []string{"x", "y"}, 0), NewLabel("note")},
		Input:   NewInput("input", "", ""),
		got:     got,
	}, "title"), got
}

func TestCustom_SubmitJSON(t *testing.T) {
	for _, test := range []struct {
		name     string
		response string
		ok       bool
	}{
		{name: "every value", response: `[null,true,false,1,null,"text"]`, ok: true},
		{name: "values after the last element", response: `[null,true,false,1,null,"text",false]`, ok: true},
		{name: "missing value", response: `[null,true,false,1,null]`},
		{name: "null toggle", response: `[null,null,false,1,null,"text"]`},
		{name: "dropdown out of range", response: `[null,true,false,2,null,"text"]`},
		{name: "not an array", response: `1`},
	} {
		t.Run(test.name, func(t *testing.T) {
			f, got := newTestForm()
			err := f.SubmitJSON([]byte(test.response), nil, nil)
			if (err == nil) != test.ok {
				t.Fatalf("SubmitJSON(%s) error = %v, want ok %v", test.response, err, test.ok)
			}
			if !test.ok {
				return
			}
			s := <-got
			if s.Label.Text != "label" || len(s.Toggles) != 2 || !s.Toggles[0].Value() || s.Toggles[1].Value() ||
				s.Extra[0].(Dropdown).Value() != 1 || s.Extra[1].(Label).Text != "note" || s.Input.Value() != "text" {
				t.Fatalf("submitted %+v", s)
			}
		})
	}
}

func TestCustom_SubmitJSONLeavesSlicesSent(t *testing.T) {
	f, got := newTestForm()
	if err := f.SubmitJSON([]byte(`[null,true,false,1,null,"text"]`), nil, nil); err != nil {
		t.Fatal(err)
	}
	<-got
	for _, e := range f.Elements() {
		if toggle, ok := e.(Toggle); ok && toggle.Value() {
			t.Fatal("submitting changed the elements of the form that was sent")
		}
	}
}

func TestCustom_ElementsExpandSlices(t *testing.T) {
	f, _ := newTestForm()
	if elements := f.Elements(); len(elements) != 6 || elements[2].(Toggle).Text != "b" || elements[4].(Label).Text != "note" {
		t.Fatalf("Elements() = %+v", elements)
	}
}

func TestCustom_NullResponseCloses(t *testing.T) {
	for _, response := range [][]byte{nil, []byte("null"), []byte(" null\n")} {
		f, got := newTestForm()
		if err := f.SubmitJSON(response, nil, nil); err != nil {
			t.Fatalf("SubmitJSON(%q) = %v", response, err)
		}
		if _, open := <-got; open {
			t.Fatalf("SubmitJSON(%q) submitted instead of closing", response)
		}
	}
}

type fieldSubmittable[T any] struct {
	Field T
}

func (fieldSubmittable[T]) Submit(Submitter, *world.Tx) {}

func TestNew_PanicsOnInvalidFields(t *testing.T) {
	toggle := NewToggle("toggle", false)
	for name, submittable := range map[string]Submittable{
		"slice of non-elements":    fieldSubmittable[[]int]{Field: []int{1}},
		"nil element":              fieldSubmittable[Element]{},
		"nil slice entry":          fieldSubmittable[[]Element]{Field: []Element{nil}},
		"pointer element":          fieldSubmittable[*Toggle]{Field: &toggle},
		"pointer slice entry":      fieldSubmittable[[]*Toggle]{Field: []*Toggle{&toggle}},
		"pointer in element slice": fieldSubmittable[[]Element]{Field: []Element{&toggle}},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("New accepted the field")
				}
			}()
			New(submittable)
		})
	}
}

type sliderSubmittable struct {
	Slider Slider
	got    chan float64
}

func (s sliderSubmittable) Submit(Submitter, *world.Tx) { s.got <- s.Slider.Value() }

func TestCustom_SliderBoundsUseClientPrecision(t *testing.T) {
	for _, test := range []struct {
		response string
		ok       bool
	}{
		{response: `[0.699999988079071]`, ok: true},
		{response: `[1.100000023841858]`, ok: true},
		{response: `[1.2]`},
		{response: `[0.6]`},
	} {
		got := make(chan float64, 1)
		f := New(sliderSubmittable{Slider: NewSlider("slider", 0.7, 1.1, 0.1, 0.9), got: got})
		if err := f.SubmitJSON([]byte(test.response), nil, nil); (err == nil) != test.ok {
			t.Fatalf("SubmitJSON(%s) error = %v, want ok %v", test.response, err, test.ok)
		}
	}
}

func TestCustom_DropdownIndexBeyondInt32(t *testing.T) {
	f, _ := newTestForm()
	if err := f.SubmitJSON([]byte(`[null,true,false,4294967296,null,"text"]`), nil, nil); err == nil {
		t.Fatal("an index past the options was accepted")
	}
}
