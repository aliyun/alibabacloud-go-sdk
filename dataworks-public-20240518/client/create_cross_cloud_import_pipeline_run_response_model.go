// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCrossCloudImportPipelineRunResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateCrossCloudImportPipelineRunResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateCrossCloudImportPipelineRunResponse
	GetStatusCode() *int32
	SetBody(v *CreateCrossCloudImportPipelineRunResponseBody) *CreateCrossCloudImportPipelineRunResponse
	GetBody() *CreateCrossCloudImportPipelineRunResponseBody
}

type CreateCrossCloudImportPipelineRunResponse struct {
	Headers    map[string]*string                             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateCrossCloudImportPipelineRunResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateCrossCloudImportPipelineRunResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateCrossCloudImportPipelineRunResponse) GoString() string {
	return s.String()
}

func (s *CreateCrossCloudImportPipelineRunResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateCrossCloudImportPipelineRunResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateCrossCloudImportPipelineRunResponse) GetBody() *CreateCrossCloudImportPipelineRunResponseBody {
	return s.Body
}

func (s *CreateCrossCloudImportPipelineRunResponse) SetHeaders(v map[string]*string) *CreateCrossCloudImportPipelineRunResponse {
	s.Headers = v
	return s
}

func (s *CreateCrossCloudImportPipelineRunResponse) SetStatusCode(v int32) *CreateCrossCloudImportPipelineRunResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateCrossCloudImportPipelineRunResponse) SetBody(v *CreateCrossCloudImportPipelineRunResponseBody) *CreateCrossCloudImportPipelineRunResponse {
	s.Body = v
	return s
}

func (s *CreateCrossCloudImportPipelineRunResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
