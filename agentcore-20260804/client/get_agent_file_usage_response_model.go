// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAgentFileUsageResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAgentFileUsageResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAgentFileUsageResponse
	GetStatusCode() *int32
	SetBody(v *GetAgentFileUsageResponseBody) *GetAgentFileUsageResponse
	GetBody() *GetAgentFileUsageResponseBody
}

type GetAgentFileUsageResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAgentFileUsageResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAgentFileUsageResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAgentFileUsageResponse) GoString() string {
	return s.String()
}

func (s *GetAgentFileUsageResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAgentFileUsageResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAgentFileUsageResponse) GetBody() *GetAgentFileUsageResponseBody {
	return s.Body
}

func (s *GetAgentFileUsageResponse) SetHeaders(v map[string]*string) *GetAgentFileUsageResponse {
	s.Headers = v
	return s
}

func (s *GetAgentFileUsageResponse) SetStatusCode(v int32) *GetAgentFileUsageResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAgentFileUsageResponse) SetBody(v *GetAgentFileUsageResponseBody) *GetAgentFileUsageResponse {
	s.Body = v
	return s
}

func (s *GetAgentFileUsageResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
