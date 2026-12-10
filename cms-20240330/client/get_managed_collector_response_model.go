// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetManagedCollectorResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetManagedCollectorResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetManagedCollectorResponse
	GetStatusCode() *int32
	SetBody(v *GetManagedCollectorResponseBody) *GetManagedCollectorResponse
	GetBody() *GetManagedCollectorResponseBody
}

type GetManagedCollectorResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetManagedCollectorResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetManagedCollectorResponse) String() string {
	return dara.Prettify(s)
}

func (s GetManagedCollectorResponse) GoString() string {
	return s.String()
}

func (s *GetManagedCollectorResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetManagedCollectorResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetManagedCollectorResponse) GetBody() *GetManagedCollectorResponseBody {
	return s.Body
}

func (s *GetManagedCollectorResponse) SetHeaders(v map[string]*string) *GetManagedCollectorResponse {
	s.Headers = v
	return s
}

func (s *GetManagedCollectorResponse) SetStatusCode(v int32) *GetManagedCollectorResponse {
	s.StatusCode = &v
	return s
}

func (s *GetManagedCollectorResponse) SetBody(v *GetManagedCollectorResponseBody) *GetManagedCollectorResponse {
	s.Body = v
	return s
}

func (s *GetManagedCollectorResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
