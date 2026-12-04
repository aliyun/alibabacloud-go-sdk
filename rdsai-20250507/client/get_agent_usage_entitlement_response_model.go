// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAgentUsageEntitlementResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAgentUsageEntitlementResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAgentUsageEntitlementResponse
	GetStatusCode() *int32
	SetBody(v *GetAgentUsageEntitlementResponseBody) *GetAgentUsageEntitlementResponse
	GetBody() *GetAgentUsageEntitlementResponseBody
}

type GetAgentUsageEntitlementResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAgentUsageEntitlementResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAgentUsageEntitlementResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAgentUsageEntitlementResponse) GoString() string {
	return s.String()
}

func (s *GetAgentUsageEntitlementResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAgentUsageEntitlementResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAgentUsageEntitlementResponse) GetBody() *GetAgentUsageEntitlementResponseBody {
	return s.Body
}

func (s *GetAgentUsageEntitlementResponse) SetHeaders(v map[string]*string) *GetAgentUsageEntitlementResponse {
	s.Headers = v
	return s
}

func (s *GetAgentUsageEntitlementResponse) SetStatusCode(v int32) *GetAgentUsageEntitlementResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAgentUsageEntitlementResponse) SetBody(v *GetAgentUsageEntitlementResponseBody) *GetAgentUsageEntitlementResponse {
	s.Body = v
	return s
}

func (s *GetAgentUsageEntitlementResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
