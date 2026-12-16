// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCrossCloudImportPipelineRunResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetCrossCloudImportPipelineRunResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetCrossCloudImportPipelineRunResponse
	GetStatusCode() *int32
	SetBody(v *GetCrossCloudImportPipelineRunResponseBody) *GetCrossCloudImportPipelineRunResponse
	GetBody() *GetCrossCloudImportPipelineRunResponseBody
}

type GetCrossCloudImportPipelineRunResponse struct {
	Headers    map[string]*string                          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetCrossCloudImportPipelineRunResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetCrossCloudImportPipelineRunResponse) String() string {
	return dara.Prettify(s)
}

func (s GetCrossCloudImportPipelineRunResponse) GoString() string {
	return s.String()
}

func (s *GetCrossCloudImportPipelineRunResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetCrossCloudImportPipelineRunResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetCrossCloudImportPipelineRunResponse) GetBody() *GetCrossCloudImportPipelineRunResponseBody {
	return s.Body
}

func (s *GetCrossCloudImportPipelineRunResponse) SetHeaders(v map[string]*string) *GetCrossCloudImportPipelineRunResponse {
	s.Headers = v
	return s
}

func (s *GetCrossCloudImportPipelineRunResponse) SetStatusCode(v int32) *GetCrossCloudImportPipelineRunResponse {
	s.StatusCode = &v
	return s
}

func (s *GetCrossCloudImportPipelineRunResponse) SetBody(v *GetCrossCloudImportPipelineRunResponseBody) *GetCrossCloudImportPipelineRunResponse {
	s.Body = v
	return s
}

func (s *GetCrossCloudImportPipelineRunResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
