// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExecCrossCloudImportPipelineRunResponseBody interface {
  dara.Model
  String() string
  GoString() string
  SetData(v *ExecCrossCloudImportPipelineRunResponseBodyData) *ExecCrossCloudImportPipelineRunResponseBody
  GetData() *ExecCrossCloudImportPipelineRunResponseBodyData 
  SetRequestId(v string) *ExecCrossCloudImportPipelineRunResponseBody
  GetRequestId() *string 
  SetSuccess(v bool) *ExecCrossCloudImportPipelineRunResponseBody
  GetSuccess() *bool 
}

type ExecCrossCloudImportPipelineRunResponseBody struct {
  // The business response.
  Data *ExecCrossCloudImportPipelineRunResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
  // The request ID.
  // 
  // example:
  // 
  // req-cross-cloud
  RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
  // Indicates whether the API request is successful.
  // 
  // example:
  // 
  // true
  Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ExecCrossCloudImportPipelineRunResponseBody) String() string {
  return dara.Prettify(s)
}

func (s ExecCrossCloudImportPipelineRunResponseBody) GoString() string {
  return s.String()
}

func (s *ExecCrossCloudImportPipelineRunResponseBody) GetData() *ExecCrossCloudImportPipelineRunResponseBodyData  {
  return s.Data
}

func (s *ExecCrossCloudImportPipelineRunResponseBody) GetRequestId() *string  {
  return s.RequestId
}

func (s *ExecCrossCloudImportPipelineRunResponseBody) GetSuccess() *bool  {
  return s.Success
}

func (s *ExecCrossCloudImportPipelineRunResponseBody) SetData(v *ExecCrossCloudImportPipelineRunResponseBodyData) *ExecCrossCloudImportPipelineRunResponseBody {
  s.Data = v
  return s
}

func (s *ExecCrossCloudImportPipelineRunResponseBody) SetRequestId(v string) *ExecCrossCloudImportPipelineRunResponseBody {
  s.RequestId = &v
  return s
}

func (s *ExecCrossCloudImportPipelineRunResponseBody) SetSuccess(v bool) *ExecCrossCloudImportPipelineRunResponseBody {
  s.Success = &v
  return s
}

func (s *ExecCrossCloudImportPipelineRunResponseBody) Validate() error {
  if s.Data != nil {
    if err := s.Data.Validate(); err != nil {
      return err
    }
  }
  return nil
}

type ExecCrossCloudImportPipelineRunResponseBodyData struct {
  // The request ID.
  // 
  // example:
  // 
  // req-cross-cloud
  RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ExecCrossCloudImportPipelineRunResponseBodyData) String() string {
  return dara.Prettify(s)
}

func (s ExecCrossCloudImportPipelineRunResponseBodyData) GoString() string {
  return s.String()
}

func (s *ExecCrossCloudImportPipelineRunResponseBodyData) GetRequestId() *string  {
  return s.RequestId
}

func (s *ExecCrossCloudImportPipelineRunResponseBodyData) SetRequestId(v string) *ExecCrossCloudImportPipelineRunResponseBodyData {
  s.RequestId = &v
  return s
}

func (s *ExecCrossCloudImportPipelineRunResponseBodyData) Validate() error {
  return dara.Validate(s)
}

