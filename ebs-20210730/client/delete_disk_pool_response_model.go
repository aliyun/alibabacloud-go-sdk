// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteDiskPoolResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteDiskPoolResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteDiskPoolResponse
	GetStatusCode() *int32
	SetBody(v *DeleteDiskPoolResponseBody) *DeleteDiskPoolResponse
	GetBody() *DeleteDiskPoolResponseBody
}

type DeleteDiskPoolResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteDiskPoolResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteDiskPoolResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteDiskPoolResponse) GoString() string {
	return s.String()
}

func (s *DeleteDiskPoolResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteDiskPoolResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteDiskPoolResponse) GetBody() *DeleteDiskPoolResponseBody {
	return s.Body
}

func (s *DeleteDiskPoolResponse) SetHeaders(v map[string]*string) *DeleteDiskPoolResponse {
	s.Headers = v
	return s
}

func (s *DeleteDiskPoolResponse) SetStatusCode(v int32) *DeleteDiskPoolResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteDiskPoolResponse) SetBody(v *DeleteDiskPoolResponseBody) *DeleteDiskPoolResponse {
	s.Body = v
	return s
}

func (s *DeleteDiskPoolResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
