// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAgentUsageOverviewResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAgentUsageOverviewResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAgentUsageOverviewResponse
	GetStatusCode() *int32
	SetBody(v *GetAgentUsageOverviewResponseBody) *GetAgentUsageOverviewResponse
	GetBody() *GetAgentUsageOverviewResponseBody
}

type GetAgentUsageOverviewResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAgentUsageOverviewResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAgentUsageOverviewResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAgentUsageOverviewResponse) GoString() string {
	return s.String()
}

func (s *GetAgentUsageOverviewResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAgentUsageOverviewResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAgentUsageOverviewResponse) GetBody() *GetAgentUsageOverviewResponseBody {
	return s.Body
}

func (s *GetAgentUsageOverviewResponse) SetHeaders(v map[string]*string) *GetAgentUsageOverviewResponse {
	s.Headers = v
	return s
}

func (s *GetAgentUsageOverviewResponse) SetStatusCode(v int32) *GetAgentUsageOverviewResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAgentUsageOverviewResponse) SetBody(v *GetAgentUsageOverviewResponseBody) *GetAgentUsageOverviewResponse {
	s.Body = v
	return s
}

func (s *GetAgentUsageOverviewResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
