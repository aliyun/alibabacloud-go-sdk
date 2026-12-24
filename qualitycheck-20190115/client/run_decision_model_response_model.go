// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRunDecisionModelResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RunDecisionModelResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RunDecisionModelResponse
	GetStatusCode() *int32
	SetBody(v *RunDecisionModelResponseBody) *RunDecisionModelResponse
	GetBody() *RunDecisionModelResponseBody
}

type RunDecisionModelResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RunDecisionModelResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RunDecisionModelResponse) String() string {
	return dara.Prettify(s)
}

func (s RunDecisionModelResponse) GoString() string {
	return s.String()
}

func (s *RunDecisionModelResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RunDecisionModelResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RunDecisionModelResponse) GetBody() *RunDecisionModelResponseBody {
	return s.Body
}

func (s *RunDecisionModelResponse) SetHeaders(v map[string]*string) *RunDecisionModelResponse {
	s.Headers = v
	return s
}

func (s *RunDecisionModelResponse) SetStatusCode(v int32) *RunDecisionModelResponse {
	s.StatusCode = &v
	return s
}

func (s *RunDecisionModelResponse) SetBody(v *RunDecisionModelResponseBody) *RunDecisionModelResponse {
	s.Body = v
	return s
}

func (s *RunDecisionModelResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
