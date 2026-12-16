// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCrossCloudImportPipelineRunResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetCrossCloudImportPipelineRunResponseBodyData) *GetCrossCloudImportPipelineRunResponseBody
	GetData() *GetCrossCloudImportPipelineRunResponseBodyData
	SetRequestId(v string) *GetCrossCloudImportPipelineRunResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetCrossCloudImportPipelineRunResponseBody
	GetSuccess() *bool
}

type GetCrossCloudImportPipelineRunResponseBody struct {
	// The business response.
	Data *GetCrossCloudImportPipelineRunResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The ID of the request.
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

func (s GetCrossCloudImportPipelineRunResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetCrossCloudImportPipelineRunResponseBody) GoString() string {
	return s.String()
}

func (s *GetCrossCloudImportPipelineRunResponseBody) GetData() *GetCrossCloudImportPipelineRunResponseBodyData {
	return s.Data
}

func (s *GetCrossCloudImportPipelineRunResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetCrossCloudImportPipelineRunResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetCrossCloudImportPipelineRunResponseBody) SetData(v *GetCrossCloudImportPipelineRunResponseBodyData) *GetCrossCloudImportPipelineRunResponseBody {
	s.Data = v
	return s
}

func (s *GetCrossCloudImportPipelineRunResponseBody) SetRequestId(v string) *GetCrossCloudImportPipelineRunResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetCrossCloudImportPipelineRunResponseBody) SetSuccess(v bool) *GetCrossCloudImportPipelineRunResponseBody {
	s.Success = &v
	return s
}

func (s *GetCrossCloudImportPipelineRunResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetCrossCloudImportPipelineRunResponseBodyData struct {
	// The error code returned when the operation fails.
	//
	// example:
	//
	// DeploymentFailed
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The reason returned when the operation fails.
	//
	// example:
	//
	// Deployment failed
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The ID of the import pipeline run in the destination workspace.
	//
	// example:
	//
	// d4ac6c7f-bd3a-42a9-8ed1-c17efa3ef656
	ImportPipelineRunId *string `json:"ImportPipelineRunId,omitempty" xml:"ImportPipelineRunId,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// req-cross-cloud
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The status of the deployment pipeline run in the destination workspace.
	//
	// example:
	//
	// Success
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s GetCrossCloudImportPipelineRunResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetCrossCloudImportPipelineRunResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetCrossCloudImportPipelineRunResponseBodyData) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetCrossCloudImportPipelineRunResponseBodyData) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetCrossCloudImportPipelineRunResponseBodyData) GetImportPipelineRunId() *string {
	return s.ImportPipelineRunId
}

func (s *GetCrossCloudImportPipelineRunResponseBodyData) GetRequestId() *string {
	return s.RequestId
}

func (s *GetCrossCloudImportPipelineRunResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetCrossCloudImportPipelineRunResponseBodyData) SetErrorCode(v string) *GetCrossCloudImportPipelineRunResponseBodyData {
	s.ErrorCode = &v
	return s
}

func (s *GetCrossCloudImportPipelineRunResponseBodyData) SetErrorMessage(v string) *GetCrossCloudImportPipelineRunResponseBodyData {
	s.ErrorMessage = &v
	return s
}

func (s *GetCrossCloudImportPipelineRunResponseBodyData) SetImportPipelineRunId(v string) *GetCrossCloudImportPipelineRunResponseBodyData {
	s.ImportPipelineRunId = &v
	return s
}

func (s *GetCrossCloudImportPipelineRunResponseBodyData) SetRequestId(v string) *GetCrossCloudImportPipelineRunResponseBodyData {
	s.RequestId = &v
	return s
}

func (s *GetCrossCloudImportPipelineRunResponseBodyData) SetStatus(v string) *GetCrossCloudImportPipelineRunResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetCrossCloudImportPipelineRunResponseBodyData) Validate() error {
	return dara.Validate(s)
}
