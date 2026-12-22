// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteDerivedIndexResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteDerivedIndexResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteDerivedIndexResponse
	GetStatusCode() *int32
	SetBody(v *DeleteDerivedIndexResponseBody) *DeleteDerivedIndexResponse
	GetBody() *DeleteDerivedIndexResponseBody
}

type DeleteDerivedIndexResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteDerivedIndexResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteDerivedIndexResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteDerivedIndexResponse) GoString() string {
	return s.String()
}

func (s *DeleteDerivedIndexResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteDerivedIndexResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteDerivedIndexResponse) GetBody() *DeleteDerivedIndexResponseBody {
	return s.Body
}

func (s *DeleteDerivedIndexResponse) SetHeaders(v map[string]*string) *DeleteDerivedIndexResponse {
	s.Headers = v
	return s
}

func (s *DeleteDerivedIndexResponse) SetStatusCode(v int32) *DeleteDerivedIndexResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteDerivedIndexResponse) SetBody(v *DeleteDerivedIndexResponseBody) *DeleteDerivedIndexResponse {
	s.Body = v
	return s
}

func (s *DeleteDerivedIndexResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
