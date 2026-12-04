// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetTableStorageTierResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SetTableStorageTierResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SetTableStorageTierResponse
	GetStatusCode() *int32
	SetBody(v *SetTableStorageTierResponseBody) *SetTableStorageTierResponse
	GetBody() *SetTableStorageTierResponseBody
}

type SetTableStorageTierResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SetTableStorageTierResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SetTableStorageTierResponse) String() string {
	return dara.Prettify(s)
}

func (s SetTableStorageTierResponse) GoString() string {
	return s.String()
}

func (s *SetTableStorageTierResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SetTableStorageTierResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SetTableStorageTierResponse) GetBody() *SetTableStorageTierResponseBody {
	return s.Body
}

func (s *SetTableStorageTierResponse) SetHeaders(v map[string]*string) *SetTableStorageTierResponse {
	s.Headers = v
	return s
}

func (s *SetTableStorageTierResponse) SetStatusCode(v int32) *SetTableStorageTierResponse {
	s.StatusCode = &v
	return s
}

func (s *SetTableStorageTierResponse) SetBody(v *SetTableStorageTierResponseBody) *SetTableStorageTierResponse {
	s.Body = v
	return s
}

func (s *SetTableStorageTierResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
