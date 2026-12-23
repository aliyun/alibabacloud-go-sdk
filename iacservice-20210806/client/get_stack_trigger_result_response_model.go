// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStackTriggerResultResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetStackTriggerResultResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetStackTriggerResultResponse
	GetStatusCode() *int32
	SetBody(v *GetStackTriggerResultResponseBody) *GetStackTriggerResultResponse
	GetBody() *GetStackTriggerResultResponseBody
}

type GetStackTriggerResultResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetStackTriggerResultResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetStackTriggerResultResponse) String() string {
	return dara.Prettify(s)
}

func (s GetStackTriggerResultResponse) GoString() string {
	return s.String()
}

func (s *GetStackTriggerResultResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetStackTriggerResultResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetStackTriggerResultResponse) GetBody() *GetStackTriggerResultResponseBody {
	return s.Body
}

func (s *GetStackTriggerResultResponse) SetHeaders(v map[string]*string) *GetStackTriggerResultResponse {
	s.Headers = v
	return s
}

func (s *GetStackTriggerResultResponse) SetStatusCode(v int32) *GetStackTriggerResultResponse {
	s.StatusCode = &v
	return s
}

func (s *GetStackTriggerResultResponse) SetBody(v *GetStackTriggerResultResponseBody) *GetStackTriggerResultResponse {
	s.Body = v
	return s
}

func (s *GetStackTriggerResultResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
