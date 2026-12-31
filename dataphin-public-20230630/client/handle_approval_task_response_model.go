// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iHandleApprovalTaskResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *HandleApprovalTaskResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *HandleApprovalTaskResponse
	GetStatusCode() *int32
	SetBody(v *HandleApprovalTaskResponseBody) *HandleApprovalTaskResponse
	GetBody() *HandleApprovalTaskResponseBody
}

type HandleApprovalTaskResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *HandleApprovalTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s HandleApprovalTaskResponse) String() string {
	return dara.Prettify(s)
}

func (s HandleApprovalTaskResponse) GoString() string {
	return s.String()
}

func (s *HandleApprovalTaskResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *HandleApprovalTaskResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *HandleApprovalTaskResponse) GetBody() *HandleApprovalTaskResponseBody {
	return s.Body
}

func (s *HandleApprovalTaskResponse) SetHeaders(v map[string]*string) *HandleApprovalTaskResponse {
	s.Headers = v
	return s
}

func (s *HandleApprovalTaskResponse) SetStatusCode(v int32) *HandleApprovalTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *HandleApprovalTaskResponse) SetBody(v *HandleApprovalTaskResponseBody) *HandleApprovalTaskResponse {
	s.Body = v
	return s
}

func (s *HandleApprovalTaskResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
