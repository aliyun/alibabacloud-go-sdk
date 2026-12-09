// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetRLFlowAnalysisResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetRLFlowAnalysisResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetRLFlowAnalysisResponse
	GetStatusCode() *int32
	SetBody(v *GetRLFlowAnalysisResponseBody) *GetRLFlowAnalysisResponse
	GetBody() *GetRLFlowAnalysisResponseBody
}

type GetRLFlowAnalysisResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetRLFlowAnalysisResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetRLFlowAnalysisResponse) String() string {
	return dara.Prettify(s)
}

func (s GetRLFlowAnalysisResponse) GoString() string {
	return s.String()
}

func (s *GetRLFlowAnalysisResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetRLFlowAnalysisResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetRLFlowAnalysisResponse) GetBody() *GetRLFlowAnalysisResponseBody {
	return s.Body
}

func (s *GetRLFlowAnalysisResponse) SetHeaders(v map[string]*string) *GetRLFlowAnalysisResponse {
	s.Headers = v
	return s
}

func (s *GetRLFlowAnalysisResponse) SetStatusCode(v int32) *GetRLFlowAnalysisResponse {
	s.StatusCode = &v
	return s
}

func (s *GetRLFlowAnalysisResponse) SetBody(v *GetRLFlowAnalysisResponseBody) *GetRLFlowAnalysisResponse {
	s.Body = v
	return s
}

func (s *GetRLFlowAnalysisResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
