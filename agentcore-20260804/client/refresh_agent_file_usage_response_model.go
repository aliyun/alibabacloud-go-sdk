// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRefreshAgentFileUsageResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RefreshAgentFileUsageResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RefreshAgentFileUsageResponse
	GetStatusCode() *int32
	SetBody(v *RefreshAgentFileUsageResponseBody) *RefreshAgentFileUsageResponse
	GetBody() *RefreshAgentFileUsageResponseBody
}

type RefreshAgentFileUsageResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RefreshAgentFileUsageResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RefreshAgentFileUsageResponse) String() string {
	return dara.Prettify(s)
}

func (s RefreshAgentFileUsageResponse) GoString() string {
	return s.String()
}

func (s *RefreshAgentFileUsageResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RefreshAgentFileUsageResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RefreshAgentFileUsageResponse) GetBody() *RefreshAgentFileUsageResponseBody {
	return s.Body
}

func (s *RefreshAgentFileUsageResponse) SetHeaders(v map[string]*string) *RefreshAgentFileUsageResponse {
	s.Headers = v
	return s
}

func (s *RefreshAgentFileUsageResponse) SetStatusCode(v int32) *RefreshAgentFileUsageResponse {
	s.StatusCode = &v
	return s
}

func (s *RefreshAgentFileUsageResponse) SetBody(v *RefreshAgentFileUsageResponseBody) *RefreshAgentFileUsageResponse {
	s.Body = v
	return s
}

func (s *RefreshAgentFileUsageResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
