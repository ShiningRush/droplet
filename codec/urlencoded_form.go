package codec

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/shiningrush/droplet/data"
)

// URLEncodedForm decodes form fields from the request body.
type URLEncodedForm struct{}

func (*URLEncodedForm) ContentType() []string {
	return []string{"application/x-www-form-urlencoded"}
}

func (*URLEncodedForm) UnmarshalSearchMap(req *http.Request) (SearchMap, error) {
	body, err := data.CopyBody(req)
	if err != nil {
		return nil, err
	}
	values, err := url.ParseQuery(string(body))
	if err != nil {
		return nil, fmt.Errorf("decode URL-encoded form: %w", err)
	}

	fields := make(SearchMap, len(values))
	for key := range values {
		// SearchMap holds one value per field. Match net/http's first-value convention.
		fields[key] = []byte(values.Get(key))
	}
	return fields, nil
}

func (*URLEncodedForm) Marshal(interface{}) ([]byte, error) {
	return nil, errors.New("URLEncodedForm does not support marshaling")
}
