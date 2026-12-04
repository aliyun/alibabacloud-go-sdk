// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetResourceInfoResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetResourceInfoResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetResourceInfoResponse
	GetStatusCode() *int32
	SetBody(v *GetResourceInfoResponseBody) *GetResourceInfoResponse
	GetBody() *GetResourceInfoResponseBody
}

type GetResourceInfoResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetResourceInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetResourceInfoResponse) String() string {
	return dara.Prettify(s)
}

func (s GetResourceInfoResponse) GoString() string {
	return s.String()
}

func (s *GetResourceInfoResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetResourceInfoResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetResourceInfoResponse) GetBody() *GetResourceInfoResponseBody {
	return s.Body
}

func (s *GetResourceInfoResponse) SetHeaders(v map[string]*string) *GetResourceInfoResponse {
	s.Headers = v
	return s
}

func (s *GetResourceInfoResponse) SetStatusCode(v int32) *GetResourceInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *GetResourceInfoResponse) SetBody(v *GetResourceInfoResponseBody) *GetResourceInfoResponse {
	s.Body = v
	return s
}

func (s *GetResourceInfoResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
