package form

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"unicode/utf8"

	"github.com/df-mc/dragonfly/server/world"
)

// Form represents a form that may be sent to a Submitter. The three types of forms, custom forms, menu forms
// and modal forms implement this interface.
type Form interface {
	json.Marshaler
	SubmitJSON(b []byte, submitter Submitter, tx *world.Tx) error
}

// Custom represents a form that may be sent to a player and has fields that should be filled out by the
// player that the form is sent to.
type Custom struct {
	title       string
	submittable Submittable
}

// MarshalJSON ...
func (f Custom) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]any{
		"type":    "custom_form",
		"title":   f.title,
		"content": f.Elements(),
	})
}

// New creates a new (custom) form with the title passed and returns it. The title is formatted according to
// the rules of fmt.Sprintln.
// The submittable passed is used to create the structure of the form. The values of the Submittable's form
// fields are used to set text, defaults and placeholders. A field may also be a slice of elements, which
// adds each of them in order, so a form may hold a number of elements only known when it is created. If the
// Submittable passed is not a struct, New panics. New also panics if one of the exported fields of the
// Submittable is not an element or a slice of elements, or if an element is nil or a pointer.
func New(submittable Submittable, title ...any) Custom {
	t := reflect.TypeOf(submittable)
	if t.Kind() != reflect.Struct {
		panic("submittable must be struct")
	}
	f := Custom{title: format(title), submittable: submittable}
	f.verify()
	return f
}

// Title returns the formatted title passed when the form was created using New().
func (f Custom) Title() string {
	return f.title
}

// Elements returns a list of all elements as set in the Submittable passed to form.New(), with the elements
// of slice fields in their place.
func (f Custom) Elements() []Element {
	v := reflect.ValueOf(f.submittable)
	elements := make([]Element, 0, v.NumField())
	for i := 0; i < v.NumField(); i++ {
		if !v.Type().Field(i).IsExported() {
			continue
		}
		field := v.Field(i)
		if field.Type().Implements(elementType) {
			elements = append(elements, field.Interface().(Element))
			continue
		}
		for j := 0; j < field.Len(); j++ {
			elements = append(elements, field.Index(j).Interface().(Element))
		}
	}
	return elements
}

// SubmitJSON submits a JSON data slice to the form. The form will check all values in the JSON array passed,
// making sure their values are valid for the form's elements. Values after the last element are ignored.
// If the values are valid and can be parsed properly, the Submittable.Submit() method of the form's Submittable is
// called and the fields of the Submittable will be filled out. A nil or null response closes the form.
func (f Custom) SubmitJSON(b []byte, submitter Submitter, tx *world.Tx) error {
	if closed(b) {
		if closer, ok := f.submittable.(Closer); ok {
			closer.Close(submitter, tx)
		}
		return nil
	}

	values, err := parseValues(f.Elements(), b)
	if err != nil {
		return err
	}
	v := reflect.New(reflect.TypeOf(f.submittable)).Elem()
	v.Set(reflect.ValueOf(f.submittable))
	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		if !field.CanSet() {
			continue
		}
		if field.Type().Implements(elementType) {
			field.Set(reflect.ValueOf(values[0]))
			values = values[1:]
			continue
		}
		filled := reflect.MakeSlice(field.Type(), field.Len(), field.Len())
		for j := 0; j < field.Len(); j++ {
			filled.Index(j).Set(reflect.ValueOf(values[0]))
			values = values[1:]
		}
		field.Set(filled)
	}

	v.Interface().(Submittable).Submit(submitter, tx)

	return nil
}

// closed reports whether a form response means the form was closed.
func closed(b []byte) bool {
	return b == nil || bytes.Equal(bytes.TrimSpace(b), []byte("null"))
}

// parseValues decodes the response b for the elements passed. It returns the elements with the submitted
// values filled out, and read only elements as passed.
func parseValues(elements []Element, b []byte) ([]Element, error) {
	dec := json.NewDecoder(bytes.NewBuffer(b))
	dec.UseNumber()

	var data []any
	if err := dec.Decode(&data); err != nil {
		return nil, fmt.Errorf("error decoding JSON data to slice: %w", err)
	}
	if len(data) < len(elements) {
		return nil, fmt.Errorf("form JSON data array does not have enough values")
	}
	values := make([]Element, len(elements))
	for i, e := range elements {
		if elementReadonly(e) {
			values[i] = e
			continue
		}
		value, err := parseValue(e, data[i])
		if err != nil {
			return nil, fmt.Errorf("error parsing form response value: %w", err)
		}
		values[i] = value
	}
	return values, nil
}

// elementReadonly returns true if the element is read only.
func elementReadonly(e Element) bool {
	switch e.(type) {
	case Divider, Header, Label:
		return true
	default:
		return false
	}
}

// parseValue parses a value into the Element passed and returns it. If the value is not valid for the
// element, an error is returned.
func parseValue(elem Element, s any) (Element, error) {
	var ok bool

	switch element := elem.(type) {
	case Input:
		element.value, ok = s.(string)
		if !ok {
			return nil, fmt.Errorf("value %v is not allowed for input element", s)
		}
		if !utf8.ValidString(element.value) {
			return nil, fmt.Errorf("value %v is not valid UTF8", s)
		}
		return element, nil
	case Toggle:
		element.value, ok = s.(bool)
		if !ok {
			return nil, fmt.Errorf("value %v is not allowed for toggle element", s)
		}
		return element, nil
	case Slider:
		v, ok := s.(json.Number)
		f, err := v.Float64()
		if !ok || err != nil {
			return nil, fmt.Errorf("value %v is not allowed for slider element", s)
		}
		if float32(f) > float32(element.Max) || float32(f) < float32(element.Min) {
			return nil, fmt.Errorf("slider value %v is out of range %v-%v", f, element.Min, element.Max)
		}
		element.value = f
		return element, nil
	case Dropdown:
		v, ok := s.(json.Number)
		f, err := v.Int64()
		if !ok || err != nil {
			return nil, fmt.Errorf("value %v is not allowed for dropdown element", s)
		}
		if f < 0 || f >= int64(len(element.Options)) {
			return nil, fmt.Errorf("dropdown value %v is out of range %v-%v", f, 0, len(element.Options)-1)
		}
		element.value = int(f)
		return element, nil
	case StepSlider:
		v, ok := s.(json.Number)
		f, err := v.Int64()
		if !ok || err != nil {
			return nil, fmt.Errorf("value %v is not allowed for dropdown element", s)
		}
		if f < 0 || f >= int64(len(element.Options)) {
			return nil, fmt.Errorf("dropdown value %v is out of range %v-%v", f, 0, len(element.Options)-1)
		}
		element.value = int(f)
		return element, nil
	}
	return nil, fmt.Errorf("element %T does not take a value", elem)
}

// elementType is the type of the Element interface.
var elementType = reflect.TypeOf((*Element)(nil)).Elem()

// verify verifies if the form is valid, checking if the fields all are elements or slices of elements. It
// panics if the form is not valid.
func (f Custom) verify() {
	v := reflect.ValueOf(f.submittable)
	for i := 0; i < v.NumField(); i++ {
		if !v.Type().Field(i).IsExported() {
			continue
		}
		field := v.Field(i)
		if field.Type().Implements(elementType) {
			verifyElement(field)
			continue
		}
		if field.Kind() != reflect.Slice || !field.Type().Elem().Implements(elementType) {
			panic("all exported fields must implement form.Element interface or be slices of form.Element")
		}
		for j := 0; j < field.Len(); j++ {
			verifyElement(field.Index(j))
		}
	}
}

// verifyElement panics if the element held by v is nil or a pointer, which cannot hold a submitted value.
func verifyElement(v reflect.Value) {
	if v.Kind() == reflect.Interface {
		v = v.Elem()
	}
	if !v.IsValid() || v.Kind() == reflect.Pointer {
		panic("form elements must not be nil or pointers")
	}
}

// format is a utility function to format a list of values to have spaces between them, but no newline at the
// end.
func format(a []any) string {
	return strings.TrimSuffix(strings.TrimSuffix(fmt.Sprintln(a...), "\n"), "\n")
}
