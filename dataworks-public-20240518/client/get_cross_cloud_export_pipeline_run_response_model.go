// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCrossCloudExportPipelineRunResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetCrossCloudExportPipelineRunResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetCrossCloudExportPipelineRunResponse
	GetStatusCode() *int32
	SetBody(v *GetCrossCloudExportPipelineRunResponseBody) *GetCrossCloudExportPipelineRunResponse
	GetBody() *GetCrossCloudExportPipelineRunResponseBody
}

type GetCrossCloudExportPipelineRunResponse struct {
	Headers    map[string]*string                          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetCrossCloudExportPipelineRunResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetCrossCloudExportPipelineRunResponse) String() string {
	return dara.Prettify(s)
}

func (s GetCrossCloudExportPipelineRunResponse) GoString() string {
	return s.String()
}

func (s *GetCrossCloudExportPipelineRunResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetCrossCloudExportPipelineRunResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetCrossCloudExportPipelineRunResponse) GetBody() *GetCrossCloudExportPipelineRunResponseBody {
	return s.Body
}

func (s *GetCrossCloudExportPipelineRunResponse) SetHeaders(v map[string]*string) *GetCrossCloudExportPipelineRunResponse {
	s.Headers = v
	return s
}

func (s *GetCrossCloudExportPipelineRunResponse) SetStatusCode(v int32) *GetCrossCloudExportPipelineRunResponse {
	s.StatusCode = &v
	return s
}

func (s *GetCrossCloudExportPipelineRunResponse) SetBody(v *GetCrossCloudExportPipelineRunResponseBody) *GetCrossCloudExportPipelineRunResponse {
	s.Body = v
	return s
}

func (s *GetCrossCloudExportPipelineRunResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
