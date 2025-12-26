package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// decodeJSONStrict decodes JSON and rejects unknown fields.
func decodeJSONStrict(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	// Reject trailing junk
	if dec.More() {
		return fmt.Errorf("unexpected additional JSON content")
	}
	// If there is another token, that's also junk (covers whitespace-only fine).
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		if err == nil {
			return fmt.Errorf("unexpected additional JSON content")
		}
		return err
	}
	return nil
}





