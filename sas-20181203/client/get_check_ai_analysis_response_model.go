// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCheckAiAnalysisResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetCheckAiAnalysisResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetCheckAiAnalysisResponse
	GetStatusCode() *int32
	SetBody(v *GetCheckAiAnalysisResponseBody) *GetCheckAiAnalysisResponse
	GetBody() *GetCheckAiAnalysisResponseBody
}

type GetCheckAiAnalysisResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetCheckAiAnalysisResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetCheckAiAnalysisResponse) String() string {
	return dara.Prettify(s)
}

func (s GetCheckAiAnalysisResponse) GoString() string {
	return s.String()
}

func (s *GetCheckAiAnalysisResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetCheckAiAnalysisResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetCheckAiAnalysisResponse) GetBody() *GetCheckAiAnalysisResponseBody {
	return s.Body
}

func (s *GetCheckAiAnalysisResponse) SetHeaders(v map[string]*string) *GetCheckAiAnalysisResponse {
	s.Headers = v
	return s
}

func (s *GetCheckAiAnalysisResponse) SetStatusCode(v int32) *GetCheckAiAnalysisResponse {
	s.StatusCode = &v
	return s
}

func (s *GetCheckAiAnalysisResponse) SetBody(v *GetCheckAiAnalysisResponseBody) *GetCheckAiAnalysisResponse {
	s.Body = v
	return s
}

func (s *GetCheckAiAnalysisResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
