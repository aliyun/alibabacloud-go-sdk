// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetRdGlobalOnceTaskResultInfoResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetRdGlobalOnceTaskResultInfoResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetRdGlobalOnceTaskResultInfoResponse
	GetStatusCode() *int32
	SetBody(v *GetRdGlobalOnceTaskResultInfoResponseBody) *GetRdGlobalOnceTaskResultInfoResponse
	GetBody() *GetRdGlobalOnceTaskResultInfoResponseBody
}

type GetRdGlobalOnceTaskResultInfoResponse struct {
	Headers    map[string]*string                         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetRdGlobalOnceTaskResultInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetRdGlobalOnceTaskResultInfoResponse) String() string {
	return dara.Prettify(s)
}

func (s GetRdGlobalOnceTaskResultInfoResponse) GoString() string {
	return s.String()
}

func (s *GetRdGlobalOnceTaskResultInfoResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetRdGlobalOnceTaskResultInfoResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetRdGlobalOnceTaskResultInfoResponse) GetBody() *GetRdGlobalOnceTaskResultInfoResponseBody {
	return s.Body
}

func (s *GetRdGlobalOnceTaskResultInfoResponse) SetHeaders(v map[string]*string) *GetRdGlobalOnceTaskResultInfoResponse {
	s.Headers = v
	return s
}

func (s *GetRdGlobalOnceTaskResultInfoResponse) SetStatusCode(v int32) *GetRdGlobalOnceTaskResultInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *GetRdGlobalOnceTaskResultInfoResponse) SetBody(v *GetRdGlobalOnceTaskResultInfoResponseBody) *GetRdGlobalOnceTaskResultInfoResponse {
	s.Body = v
	return s
}

func (s *GetRdGlobalOnceTaskResultInfoResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
