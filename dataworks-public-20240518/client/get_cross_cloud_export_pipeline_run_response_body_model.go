// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCrossCloudExportPipelineRunResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetCrossCloudExportPipelineRunResponseBodyData) *GetCrossCloudExportPipelineRunResponseBody
	GetData() *GetCrossCloudExportPipelineRunResponseBodyData
	SetRequestId(v string) *GetCrossCloudExportPipelineRunResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetCrossCloudExportPipelineRunResponseBody
	GetSuccess() *bool
}

type GetCrossCloudExportPipelineRunResponseBody struct {
	// The business response.
	Data *GetCrossCloudExportPipelineRunResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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

func (s GetCrossCloudExportPipelineRunResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetCrossCloudExportPipelineRunResponseBody) GoString() string {
	return s.String()
}

func (s *GetCrossCloudExportPipelineRunResponseBody) GetData() *GetCrossCloudExportPipelineRunResponseBodyData {
	return s.Data
}

func (s *GetCrossCloudExportPipelineRunResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetCrossCloudExportPipelineRunResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetCrossCloudExportPipelineRunResponseBody) SetData(v *GetCrossCloudExportPipelineRunResponseBodyData) *GetCrossCloudExportPipelineRunResponseBody {
	s.Data = v
	return s
}

func (s *GetCrossCloudExportPipelineRunResponseBody) SetRequestId(v string) *GetCrossCloudExportPipelineRunResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetCrossCloudExportPipelineRunResponseBody) SetSuccess(v bool) *GetCrossCloudExportPipelineRunResponseBody {
	s.Success = &v
	return s
}

func (s *GetCrossCloudExportPipelineRunResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetCrossCloudExportPipelineRunResponseBodyData struct {
	// The HTTPS download URL for the deployment package. The URL is valid for 1 hour and grants read access only to this package. After expiration, query the same export run ID again.
	//
	// example:
	//
	// https://example-bucket.oss-cn-hangzhou.aliyuncs.com/package.zip
	DownloadUrl *string `json:"DownloadUrl,omitempty" xml:"DownloadUrl,omitempty"`
	// The error code returned when the task fails.
	//
	// example:
	//
	// DeploymentFailed
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message returned when the task fails.
	//
	// example:
	//
	// Deployment failed
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The ID of the export run in the source workspace.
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
	// The status of the export task.
	//
	// example:
	//
	// Success
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s GetCrossCloudExportPipelineRunResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetCrossCloudExportPipelineRunResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetCrossCloudExportPipelineRunResponseBodyData) GetDownloadUrl() *string {
	return s.DownloadUrl
}

func (s *GetCrossCloudExportPipelineRunResponseBodyData) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetCrossCloudExportPipelineRunResponseBodyData) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetCrossCloudExportPipelineRunResponseBodyData) GetExportPipelineRunId() *string {
	return s.ExportPipelineRunId
}

func (s *GetCrossCloudExportPipelineRunResponseBodyData) GetRequestId() *string {
	return s.RequestId
}

func (s *GetCrossCloudExportPipelineRunResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetCrossCloudExportPipelineRunResponseBodyData) SetDownloadUrl(v string) *GetCrossCloudExportPipelineRunResponseBodyData {
	s.DownloadUrl = &v
	return s
}

func (s *GetCrossCloudExportPipelineRunResponseBodyData) SetErrorCode(v string) *GetCrossCloudExportPipelineRunResponseBodyData {
	s.ErrorCode = &v
	return s
}

func (s *GetCrossCloudExportPipelineRunResponseBodyData) SetErrorMessage(v string) *GetCrossCloudExportPipelineRunResponseBodyData {
	s.ErrorMessage = &v
	return s
}

func (s *GetCrossCloudExportPipelineRunResponseBodyData) SetExportPipelineRunId(v string) *GetCrossCloudExportPipelineRunResponseBodyData {
	s.ExportPipelineRunId = &v
	return s
}

func (s *GetCrossCloudExportPipelineRunResponseBodyData) SetRequestId(v string) *GetCrossCloudExportPipelineRunResponseBodyData {
	s.RequestId = &v
	return s
}

func (s *GetCrossCloudExportPipelineRunResponseBodyData) SetStatus(v string) *GetCrossCloudExportPipelineRunResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetCrossCloudExportPipelineRunResponseBodyData) Validate() error {
	return dara.Validate(s)
}
