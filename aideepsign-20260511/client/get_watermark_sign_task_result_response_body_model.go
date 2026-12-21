// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetWatermarkSignTaskResultResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetWatermarkSignTaskResultResponseBody
	GetCode() *string
	SetErrorCode(v string) *GetWatermarkSignTaskResultResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *GetWatermarkSignTaskResultResponseBody
	GetErrorMessage() *string
	SetHttpStatusCode(v int32) *GetWatermarkSignTaskResultResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetWatermarkSignTaskResultResponseBody
	GetMessage() *string
	SetObjectKey(v string) *GetWatermarkSignTaskResultResponseBody
	GetObjectKey() *string
	SetRequestId(v string) *GetWatermarkSignTaskResultResponseBody
	GetRequestId() *string
	SetSignedFileUrl(v string) *GetWatermarkSignTaskResultResponseBody
	GetSignedFileUrl() *string
	SetStage(v string) *GetWatermarkSignTaskResultResponseBody
	GetStage() *string
	SetStatus(v string) *GetWatermarkSignTaskResultResponseBody
	GetStatus() *string
	SetSuccess(v bool) *GetWatermarkSignTaskResultResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *GetWatermarkSignTaskResultResponseBody
	GetTaskId() *string
}

type GetWatermarkSignTaskResultResponseBody struct {
	// The **business error code**. `"OK"` is returned when the request succeeds.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The error code of the task. This parameter is returned when Status is FAILED.
	//
	// example:
	//
	// C2PA_CERTIFICATE_SERVICE_UNAVAILABLE
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message of the task. This parameter is returned under the same conditions as ErrorCode.
	//
	// example:
	//
	// the certificate service is temporarily unavailable
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The error message returned when the task fails.
	//
	// example:
	//
	// mediaFakeCheck error: code=4010 message=async poll timeout after 30 retries, uuid:D9390706E5EC263C09825D414601BDE7_33.63.90.51_1784254068.723000_937
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The destination object key returned when the signing result is written to the user\"s bucket. This parameter is returned only when the task succeeds.
	//
	// example:
	//
	// ai-deepsign-signed/example_signed.png
	ObjectKey *string `json:"ObjectKey,omitempty" xml:"ObjectKey,omitempty"`
	// Id of the request
	//
	// example:
	//
	// A1B2C3D4-E5F6-7890-ABCD-EF1234567890
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The temporary download URL of the signed file. This parameter is returned when the task succeeds in internal bucket mode.
	//
	// example:
	//
	// https://example-bucket.oss-cn-hangzhou.aliyuncs.com/example_signed.png?Expires=1788000000&Signature=***
	SignedFileUrl *string `json:"SignedFileUrl,omitempty" xml:"SignedFileUrl,omitempty"`
	// The current processing stage. Valid values:
	//
	// - WATERMARK: The invisible watermark embedding stage.
	//
	// - SIGNING: The C2PA signing stage.
	//
	// example:
	//
	// SIGNING
	Stage *string `json:"Stage,omitempty" xml:"Stage,omitempty"`
	// The status of the task. Valid values:
	//
	// - PROCESSING: The task is being processed.
	//
	// - SUCCEEDED: The task succeeded. This is a terminal state.
	//
	// - FAILED: The task failed. This is a terminal state.
	//
	// - CANCELED: The task is canceled. This is a terminal state.
	//
	// example:
	//
	// SUCCEEDED
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// Indicates whether the request succeeded.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The ID of the combined task.
	//
	// example:
	//
	// f47ac10b-58cc-4372-a567-0e02b2c3d479
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s GetWatermarkSignTaskResultResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetWatermarkSignTaskResultResponseBody) GoString() string {
	return s.String()
}

func (s *GetWatermarkSignTaskResultResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetWatermarkSignTaskResultResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetWatermarkSignTaskResultResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetWatermarkSignTaskResultResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetWatermarkSignTaskResultResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetWatermarkSignTaskResultResponseBody) GetObjectKey() *string {
	return s.ObjectKey
}

func (s *GetWatermarkSignTaskResultResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetWatermarkSignTaskResultResponseBody) GetSignedFileUrl() *string {
	return s.SignedFileUrl
}

func (s *GetWatermarkSignTaskResultResponseBody) GetStage() *string {
	return s.Stage
}

func (s *GetWatermarkSignTaskResultResponseBody) GetStatus() *string {
	return s.Status
}

func (s *GetWatermarkSignTaskResultResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetWatermarkSignTaskResultResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *GetWatermarkSignTaskResultResponseBody) SetCode(v string) *GetWatermarkSignTaskResultResponseBody {
	s.Code = &v
	return s
}

func (s *GetWatermarkSignTaskResultResponseBody) SetErrorCode(v string) *GetWatermarkSignTaskResultResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetWatermarkSignTaskResultResponseBody) SetErrorMessage(v string) *GetWatermarkSignTaskResultResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *GetWatermarkSignTaskResultResponseBody) SetHttpStatusCode(v int32) *GetWatermarkSignTaskResultResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetWatermarkSignTaskResultResponseBody) SetMessage(v string) *GetWatermarkSignTaskResultResponseBody {
	s.Message = &v
	return s
}

func (s *GetWatermarkSignTaskResultResponseBody) SetObjectKey(v string) *GetWatermarkSignTaskResultResponseBody {
	s.ObjectKey = &v
	return s
}

func (s *GetWatermarkSignTaskResultResponseBody) SetRequestId(v string) *GetWatermarkSignTaskResultResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetWatermarkSignTaskResultResponseBody) SetSignedFileUrl(v string) *GetWatermarkSignTaskResultResponseBody {
	s.SignedFileUrl = &v
	return s
}

func (s *GetWatermarkSignTaskResultResponseBody) SetStage(v string) *GetWatermarkSignTaskResultResponseBody {
	s.Stage = &v
	return s
}

func (s *GetWatermarkSignTaskResultResponseBody) SetStatus(v string) *GetWatermarkSignTaskResultResponseBody {
	s.Status = &v
	return s
}

func (s *GetWatermarkSignTaskResultResponseBody) SetSuccess(v bool) *GetWatermarkSignTaskResultResponseBody {
	s.Success = &v
	return s
}

func (s *GetWatermarkSignTaskResultResponseBody) SetTaskId(v string) *GetWatermarkSignTaskResultResponseBody {
	s.TaskId = &v
	return s
}

func (s *GetWatermarkSignTaskResultResponseBody) Validate() error {
	return dara.Validate(s)
}
