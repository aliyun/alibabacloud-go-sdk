// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInitSasPostPaidAsyncResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *InitSasPostPaidAsyncResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *InitSasPostPaidAsyncResponse
	GetStatusCode() *int32
	SetBody(v *InitSasPostPaidAsyncResponseBody) *InitSasPostPaidAsyncResponse
	GetBody() *InitSasPostPaidAsyncResponseBody
}

type InitSasPostPaidAsyncResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *InitSasPostPaidAsyncResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s InitSasPostPaidAsyncResponse) String() string {
	return dara.Prettify(s)
}

func (s InitSasPostPaidAsyncResponse) GoString() string {
	return s.String()
}

func (s *InitSasPostPaidAsyncResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *InitSasPostPaidAsyncResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *InitSasPostPaidAsyncResponse) GetBody() *InitSasPostPaidAsyncResponseBody {
	return s.Body
}

func (s *InitSasPostPaidAsyncResponse) SetHeaders(v map[string]*string) *InitSasPostPaidAsyncResponse {
	s.Headers = v
	return s
}

func (s *InitSasPostPaidAsyncResponse) SetStatusCode(v int32) *InitSasPostPaidAsyncResponse {
	s.StatusCode = &v
	return s
}

func (s *InitSasPostPaidAsyncResponse) SetBody(v *InitSasPostPaidAsyncResponseBody) *InitSasPostPaidAsyncResponse {
	s.Body = v
	return s
}

func (s *InitSasPostPaidAsyncResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
