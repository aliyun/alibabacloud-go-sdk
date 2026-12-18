// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateDiskPoolResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateDiskPoolResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateDiskPoolResponse
	GetStatusCode() *int32
	SetBody(v *UpdateDiskPoolResponseBody) *UpdateDiskPoolResponse
	GetBody() *UpdateDiskPoolResponseBody
}

type UpdateDiskPoolResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateDiskPoolResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateDiskPoolResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateDiskPoolResponse) GoString() string {
	return s.String()
}

func (s *UpdateDiskPoolResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateDiskPoolResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateDiskPoolResponse) GetBody() *UpdateDiskPoolResponseBody {
	return s.Body
}

func (s *UpdateDiskPoolResponse) SetHeaders(v map[string]*string) *UpdateDiskPoolResponse {
	s.Headers = v
	return s
}

func (s *UpdateDiskPoolResponse) SetStatusCode(v int32) *UpdateDiskPoolResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateDiskPoolResponse) SetBody(v *UpdateDiskPoolResponseBody) *UpdateDiskPoolResponse {
	s.Body = v
	return s
}

func (s *UpdateDiskPoolResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
