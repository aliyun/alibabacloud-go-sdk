// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMetaAgentTrialPurchaseStatusResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetMetaAgentTrialPurchaseStatusResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetMetaAgentTrialPurchaseStatusResponse
	GetStatusCode() *int32
	SetBody(v *GetMetaAgentTrialPurchaseStatusResponseBody) *GetMetaAgentTrialPurchaseStatusResponse
	GetBody() *GetMetaAgentTrialPurchaseStatusResponseBody
}

type GetMetaAgentTrialPurchaseStatusResponse struct {
	Headers    map[string]*string                           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetMetaAgentTrialPurchaseStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetMetaAgentTrialPurchaseStatusResponse) String() string {
	return dara.Prettify(s)
}

func (s GetMetaAgentTrialPurchaseStatusResponse) GoString() string {
	return s.String()
}

func (s *GetMetaAgentTrialPurchaseStatusResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetMetaAgentTrialPurchaseStatusResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetMetaAgentTrialPurchaseStatusResponse) GetBody() *GetMetaAgentTrialPurchaseStatusResponseBody {
	return s.Body
}

func (s *GetMetaAgentTrialPurchaseStatusResponse) SetHeaders(v map[string]*string) *GetMetaAgentTrialPurchaseStatusResponse {
	s.Headers = v
	return s
}

func (s *GetMetaAgentTrialPurchaseStatusResponse) SetStatusCode(v int32) *GetMetaAgentTrialPurchaseStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *GetMetaAgentTrialPurchaseStatusResponse) SetBody(v *GetMetaAgentTrialPurchaseStatusResponseBody) *GetMetaAgentTrialPurchaseStatusResponse {
	s.Body = v
	return s
}

func (s *GetMetaAgentTrialPurchaseStatusResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
