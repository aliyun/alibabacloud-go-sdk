// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCrossCloudExportPipelineRunResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *CreateCrossCloudExportPipelineRunResponseBodyData) *CreateCrossCloudExportPipelineRunResponseBody
	GetData() *CreateCrossCloudExportPipelineRunResponseBodyData
	SetRequestId(v string) *CreateCrossCloudExportPipelineRunResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateCrossCloudExportPipelineRunResponseBody
	GetSuccess() *bool
}

type CreateCrossCloudExportPipelineRunResponseBody struct {
	// The business response.
	Data *CreateCrossCloudExportPipelineRunResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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

func (s CreateCrossCloudExportPipelineRunResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateCrossCloudExportPipelineRunResponseBody) GoString() string {
	return s.String()
}

func (s *CreateCrossCloudExportPipelineRunResponseBody) GetData() *CreateCrossCloudExportPipelineRunResponseBodyData {
	return s.Data
}

func (s *CreateCrossCloudExportPipelineRunResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateCrossCloudExportPipelineRunResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateCrossCloudExportPipelineRunResponseBody) SetData(v *CreateCrossCloudExportPipelineRunResponseBodyData) *CreateCrossCloudExportPipelineRunResponseBody {
	s.Data = v
	return s
}

func (s *CreateCrossCloudExportPipelineRunResponseBody) SetRequestId(v string) *CreateCrossCloudExportPipelineRunResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateCrossCloudExportPipelineRunResponseBody) SetSuccess(v bool) *CreateCrossCloudExportPipelineRunResponseBody {
	s.Success = &v
	return s
}

func (s *CreateCrossCloudExportPipelineRunResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateCrossCloudExportPipelineRunResponseBodyData struct {
	// The ID of the export pipeline run in the source workspace.
	//
	// example:
	//
	// 91bcd889-589a-4b97-94d0-5ec2c204b47c
	ExportPipelineRunId *string `json:"ExportPipelineRunId,omitempty" xml:"ExportPipelineRunId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// req-cross-cloud
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateCrossCloudExportPipelineRunResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateCrossCloudExportPipelineRunResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateCrossCloudExportPipelineRunResponseBodyData) GetExportPipelineRunId() *string {
	return s.ExportPipelineRunId
}

func (s *CreateCrossCloudExportPipelineRunResponseBodyData) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateCrossCloudExportPipelineRunResponseBodyData) SetExportPipelineRunId(v string) *CreateCrossCloudExportPipelineRunResponseBodyData {
	s.ExportPipelineRunId = &v
	return s
}

func (s *CreateCrossCloudExportPipelineRunResponseBodyData) SetRequestId(v string) *CreateCrossCloudExportPipelineRunResponseBodyData {
	s.RequestId = &v
	return s
}

func (s *CreateCrossCloudExportPipelineRunResponseBodyData) Validate() error {
	return dara.Validate(s)
}
