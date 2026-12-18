// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDiskPoolResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetDiskPoolResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetDiskPoolResponse
	GetStatusCode() *int32
	SetBody(v *GetDiskPoolResponseBody) *GetDiskPoolResponse
	GetBody() *GetDiskPoolResponseBody
}

type GetDiskPoolResponse struct {
	Headers    map[string]*string       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetDiskPoolResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetDiskPoolResponse) String() string {
	return dara.Prettify(s)
}

func (s GetDiskPoolResponse) GoString() string {
	return s.String()
}

func (s *GetDiskPoolResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetDiskPoolResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetDiskPoolResponse) GetBody() *GetDiskPoolResponseBody {
	return s.Body
}

func (s *GetDiskPoolResponse) SetHeaders(v map[string]*string) *GetDiskPoolResponse {
	s.Headers = v
	return s
}

func (s *GetDiskPoolResponse) SetStatusCode(v int32) *GetDiskPoolResponse {
	s.StatusCode = &v
	return s
}

func (s *GetDiskPoolResponse) SetBody(v *GetDiskPoolResponseBody) *GetDiskPoolResponse {
	s.Body = v
	return s
}

func (s *GetDiskPoolResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
