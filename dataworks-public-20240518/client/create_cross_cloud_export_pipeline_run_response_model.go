// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCrossCloudExportPipelineRunResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateCrossCloudExportPipelineRunResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateCrossCloudExportPipelineRunResponse
	GetStatusCode() *int32
	SetBody(v *CreateCrossCloudExportPipelineRunResponseBody) *CreateCrossCloudExportPipelineRunResponse
	GetBody() *CreateCrossCloudExportPipelineRunResponseBody
}

type CreateCrossCloudExportPipelineRunResponse struct {
	Headers    map[string]*string                             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateCrossCloudExportPipelineRunResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateCrossCloudExportPipelineRunResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateCrossCloudExportPipelineRunResponse) GoString() string {
	return s.String()
}

func (s *CreateCrossCloudExportPipelineRunResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateCrossCloudExportPipelineRunResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateCrossCloudExportPipelineRunResponse) GetBody() *CreateCrossCloudExportPipelineRunResponseBody {
	return s.Body
}

func (s *CreateCrossCloudExportPipelineRunResponse) SetHeaders(v map[string]*string) *CreateCrossCloudExportPipelineRunResponse {
	s.Headers = v
	return s
}

func (s *CreateCrossCloudExportPipelineRunResponse) SetStatusCode(v int32) *CreateCrossCloudExportPipelineRunResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateCrossCloudExportPipelineRunResponse) SetBody(v *CreateCrossCloudExportPipelineRunResponseBody) *CreateCrossCloudExportPipelineRunResponse {
	s.Body = v
	return s
}

func (s *CreateCrossCloudExportPipelineRunResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
