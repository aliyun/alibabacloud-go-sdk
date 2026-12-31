// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdatePipelineIncrementallyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdatePipelineIncrementallyResponseBody
	GetCode() *string
	SetData(v *UpdatePipelineIncrementallyResponseBodyData) *UpdatePipelineIncrementallyResponseBody
	GetData() *UpdatePipelineIncrementallyResponseBodyData
	SetHttpStatusCode(v int32) *UpdatePipelineIncrementallyResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *UpdatePipelineIncrementallyResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdatePipelineIncrementallyResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdatePipelineIncrementallyResponseBody
	GetSuccess() *bool
}

type UpdatePipelineIncrementallyResponseBody struct {
	// The backend response code.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The pipeline update result.
	Data *UpdatePipelineIncrementallyResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The error message returned when the request fails.
	//
	// example:
	//
	// Invalid parameter
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 82E78D6B-AA8F-1FEF-8AA3-5C9DA2A79140
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s UpdatePipelineIncrementallyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdatePipelineIncrementallyResponseBody) GoString() string {
	return s.String()
}

func (s *UpdatePipelineIncrementallyResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdatePipelineIncrementallyResponseBody) GetData() *UpdatePipelineIncrementallyResponseBodyData {
	return s.Data
}

func (s *UpdatePipelineIncrementallyResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *UpdatePipelineIncrementallyResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdatePipelineIncrementallyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdatePipelineIncrementallyResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdatePipelineIncrementallyResponseBody) SetCode(v string) *UpdatePipelineIncrementallyResponseBody {
	s.Code = &v
	return s
}

func (s *UpdatePipelineIncrementallyResponseBody) SetData(v *UpdatePipelineIncrementallyResponseBodyData) *UpdatePipelineIncrementallyResponseBody {
	s.Data = v
	return s
}

func (s *UpdatePipelineIncrementallyResponseBody) SetHttpStatusCode(v int32) *UpdatePipelineIncrementallyResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *UpdatePipelineIncrementallyResponseBody) SetMessage(v string) *UpdatePipelineIncrementallyResponseBody {
	s.Message = &v
	return s
}

func (s *UpdatePipelineIncrementallyResponseBody) SetRequestId(v string) *UpdatePipelineIncrementallyResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdatePipelineIncrementallyResponseBody) SetSuccess(v bool) *UpdatePipelineIncrementallyResponseBody {
	s.Success = &v
	return s
}

func (s *UpdatePipelineIncrementallyResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdatePipelineIncrementallyResponseBodyData struct {
	// The server host information that processes the current request. This parameter may not be returned when you only move the directory.
	//
	// example:
	//
	// worker-01 (192.0.2.10)
	HostMachine *string `json:"HostMachine,omitempty" xml:"HostMachine,omitempty"`
	// The scheduling node ID corresponding to the task.
	//
	// example:
	//
	// n_12345
	NodeId *string `json:"NodeId,omitempty" xml:"NodeId,omitempty"`
	// The pipeline ID of the task.
	//
	// example:
	//
	// 12345
	PipelineId *int64 `json:"PipelineId,omitempty" xml:"PipelineId,omitempty"`
	// The ID of the submission record to be published. This parameter is returned when a dual-environment project is successfully submitted and the submission details are obtained. This parameter is not returned when you only save the draft, only move the directory, or submit a BASIC project.
	//
	// example:
	//
	// 34567
	SubmitId *int64 `json:"SubmitId,omitempty" xml:"SubmitId,omitempty"`
	// The version number in the submission details, which is of the string type. This parameter is not returned when you only save the draft, only move the directory, or submit a BASIC project. If you need an integer version number for comparison, you can call ListPipelineVersions to obtain it.
	//
	// example:
	//
	// 8
	Version *string `json:"Version,omitempty" xml:"Version,omitempty"`
}

func (s UpdatePipelineIncrementallyResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UpdatePipelineIncrementallyResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpdatePipelineIncrementallyResponseBodyData) GetHostMachine() *string {
	return s.HostMachine
}

func (s *UpdatePipelineIncrementallyResponseBodyData) GetNodeId() *string {
	return s.NodeId
}

func (s *UpdatePipelineIncrementallyResponseBodyData) GetPipelineId() *int64 {
	return s.PipelineId
}

func (s *UpdatePipelineIncrementallyResponseBodyData) GetSubmitId() *int64 {
	return s.SubmitId
}

func (s *UpdatePipelineIncrementallyResponseBodyData) GetVersion() *string {
	return s.Version
}

func (s *UpdatePipelineIncrementallyResponseBodyData) SetHostMachine(v string) *UpdatePipelineIncrementallyResponseBodyData {
	s.HostMachine = &v
	return s
}

func (s *UpdatePipelineIncrementallyResponseBodyData) SetNodeId(v string) *UpdatePipelineIncrementallyResponseBodyData {
	s.NodeId = &v
	return s
}

func (s *UpdatePipelineIncrementallyResponseBodyData) SetPipelineId(v int64) *UpdatePipelineIncrementallyResponseBodyData {
	s.PipelineId = &v
	return s
}

func (s *UpdatePipelineIncrementallyResponseBodyData) SetSubmitId(v int64) *UpdatePipelineIncrementallyResponseBodyData {
	s.SubmitId = &v
	return s
}

func (s *UpdatePipelineIncrementallyResponseBodyData) SetVersion(v string) *UpdatePipelineIncrementallyResponseBodyData {
	s.Version = &v
	return s
}

func (s *UpdatePipelineIncrementallyResponseBodyData) Validate() error {
	return dara.Validate(s)
}
