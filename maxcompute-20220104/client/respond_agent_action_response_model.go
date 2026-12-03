// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRespondAgentActionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RespondAgentActionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RespondAgentActionResponse
	GetStatusCode() *int32
	SetBody(v *RespondAgentActionResponseBody) *RespondAgentActionResponse
	GetBody() *RespondAgentActionResponseBody
}

type RespondAgentActionResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RespondAgentActionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RespondAgentActionResponse) String() string {
	return dara.Prettify(s)
}

func (s RespondAgentActionResponse) GoString() string {
	return s.String()
}

func (s *RespondAgentActionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RespondAgentActionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RespondAgentActionResponse) GetBody() *RespondAgentActionResponseBody {
	return s.Body
}

func (s *RespondAgentActionResponse) SetHeaders(v map[string]*string) *RespondAgentActionResponse {
	s.Headers = v
	return s
}

func (s *RespondAgentActionResponse) SetStatusCode(v int32) *RespondAgentActionResponse {
	s.StatusCode = &v
	return s
}

func (s *RespondAgentActionResponse) SetBody(v *RespondAgentActionResponseBody) *RespondAgentActionResponse {
	s.Body = v
	return s
}

func (s *RespondAgentActionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
