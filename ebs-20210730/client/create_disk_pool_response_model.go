// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDiskPoolResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateDiskPoolResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateDiskPoolResponse
	GetStatusCode() *int32
	SetBody(v *CreateDiskPoolResponseBody) *CreateDiskPoolResponse
	GetBody() *CreateDiskPoolResponseBody
}

type CreateDiskPoolResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateDiskPoolResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateDiskPoolResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateDiskPoolResponse) GoString() string {
	return s.String()
}

func (s *CreateDiskPoolResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateDiskPoolResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateDiskPoolResponse) GetBody() *CreateDiskPoolResponseBody {
	return s.Body
}

func (s *CreateDiskPoolResponse) SetHeaders(v map[string]*string) *CreateDiskPoolResponse {
	s.Headers = v
	return s
}

func (s *CreateDiskPoolResponse) SetStatusCode(v int32) *CreateDiskPoolResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateDiskPoolResponse) SetBody(v *CreateDiskPoolResponseBody) *CreateDiskPoolResponse {
	s.Body = v
	return s
}

func (s *CreateDiskPoolResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
