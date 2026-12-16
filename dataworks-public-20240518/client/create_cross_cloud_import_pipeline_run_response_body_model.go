// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCrossCloudImportPipelineRunResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *CreateCrossCloudImportPipelineRunResponseBodyData) *CreateCrossCloudImportPipelineRunResponseBody
	GetData() *CreateCrossCloudImportPipelineRunResponseBodyData
	SetRequestId(v string) *CreateCrossCloudImportPipelineRunResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateCrossCloudImportPipelineRunResponseBody
	GetSuccess() *bool
}

type CreateCrossCloudImportPipelineRunResponseBody struct {
	// The business response.
	Data *CreateCrossCloudImportPipelineRunResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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

func (s CreateCrossCloudImportPipelineRunResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateCrossCloudImportPipelineRunResponseBody) GoString() string {
	return s.String()
}

func (s *CreateCrossCloudImportPipelineRunResponseBody) GetData() *CreateCrossCloudImportPipelineRunResponseBodyData {
	return s.Data
}

func (s *CreateCrossCloudImportPipelineRunResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateCrossCloudImportPipelineRunResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateCrossCloudImportPipelineRunResponseBody) SetData(v *CreateCrossCloudImportPipelineRunResponseBodyData) *CreateCrossCloudImportPipelineRunResponseBody {
	s.Data = v
	return s
}

func (s *CreateCrossCloudImportPipelineRunResponseBody) SetRequestId(v string) *CreateCrossCloudImportPipelineRunResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateCrossCloudImportPipelineRunResponseBody) SetSuccess(v bool) *CreateCrossCloudImportPipelineRunResponseBody {
	s.Success = &v
	return s
}

func (s *CreateCrossCloudImportPipelineRunResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateCrossCloudImportPipelineRunResponseBodyData struct {
	// The ID of the import pipeline run in the destination workspace.
	//
	// example:
	//
	// d4ac6c7f-bd3a-42a9-8ed1-c17efa3ef656
	ImportPipelineRunId *string `json:"ImportPipelineRunId,omitempty" xml:"ImportPipelineRunId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// req-cross-cloud
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateCrossCloudImportPipelineRunResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateCrossCloudImportPipelineRunResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateCrossCloudImportPipelineRunResponseBodyData) GetImportPipelineRunId() *string {
	return s.ImportPipelineRunId
}

func (s *CreateCrossCloudImportPipelineRunResponseBodyData) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateCrossCloudImportPipelineRunResponseBodyData) SetImportPipelineRunId(v string) *CreateCrossCloudImportPipelineRunResponseBodyData {
	s.ImportPipelineRunId = &v
	return s
}

func (s *CreateCrossCloudImportPipelineRunResponseBodyData) SetRequestId(v string) *CreateCrossCloudImportPipelineRunResponseBodyData {
	s.RequestId = &v
	return s
}

func (s *CreateCrossCloudImportPipelineRunResponseBodyData) Validate() error {
	return dara.Validate(s)
}
