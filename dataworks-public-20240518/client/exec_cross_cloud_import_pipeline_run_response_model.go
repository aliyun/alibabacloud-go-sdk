// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExecCrossCloudImportPipelineRunResponse interface {
  dara.Model
  String() string
  GoString() string
  SetHeaders(v map[string]*string) *ExecCrossCloudImportPipelineRunResponse
  GetHeaders() map[string]*string 
  SetStatusCode(v int32) *ExecCrossCloudImportPipelineRunResponse
  GetStatusCode() *int32 
  SetBody(v *ExecCrossCloudImportPipelineRunResponseBody) *ExecCrossCloudImportPipelineRunResponse
  GetBody() *ExecCrossCloudImportPipelineRunResponseBody 
}

type ExecCrossCloudImportPipelineRunResponse struct {
  Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
  StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
  Body *ExecCrossCloudImportPipelineRunResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ExecCrossCloudImportPipelineRunResponse) String() string {
  return dara.Prettify(s)
}

func (s ExecCrossCloudImportPipelineRunResponse) GoString() string {
  return s.String()
}

func (s *ExecCrossCloudImportPipelineRunResponse) GetHeaders() map[string]*string  {
  return s.Headers
}

func (s *ExecCrossCloudImportPipelineRunResponse) GetStatusCode() *int32  {
  return s.StatusCode
}

func (s *ExecCrossCloudImportPipelineRunResponse) GetBody() *ExecCrossCloudImportPipelineRunResponseBody  {
  return s.Body
}

func (s *ExecCrossCloudImportPipelineRunResponse) SetHeaders(v map[string]*string) *ExecCrossCloudImportPipelineRunResponse {
  s.Headers = v
  return s
}

func (s *ExecCrossCloudImportPipelineRunResponse) SetStatusCode(v int32) *ExecCrossCloudImportPipelineRunResponse {
  s.StatusCode = &v
  return s
}

func (s *ExecCrossCloudImportPipelineRunResponse) SetBody(v *ExecCrossCloudImportPipelineRunResponseBody) *ExecCrossCloudImportPipelineRunResponse {
  s.Body = v
  return s
}

func (s *ExecCrossCloudImportPipelineRunResponse) Validate() error {
  if s.Body != nil {
    if err := s.Body.Validate(); err != nil {
      return err
    }
  }
  return nil
}

