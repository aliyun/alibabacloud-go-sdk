// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyAIDBClusterModelResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDryRun(v bool) *ModifyAIDBClusterModelResponseBody
	GetDryRun() *bool
	SetEnvironmentVariableRemovals(v []*string) *ModifyAIDBClusterModelResponseBody
	GetEnvironmentVariableRemovals() []*string
	SetEnvironmentVariableUpserts(v map[string]*string) *ModifyAIDBClusterModelResponseBody
	GetEnvironmentVariableUpserts() map[string]*string
	SetHeadDiffs(v []*ModifyAIDBClusterModelResponseBodyHeadDiffs) *ModifyAIDBClusterModelResponseBody
	GetHeadDiffs() []*ModifyAIDBClusterModelResponseBodyHeadDiffs
	SetModelType(v string) *ModifyAIDBClusterModelResponseBody
	GetModelType() *string
	SetPreserveHeadPod(v bool) *ModifyAIDBClusterModelResponseBody
	GetPreserveHeadPod() *bool
	SetPreviewSummary(v []*string) *ModifyAIDBClusterModelResponseBody
	GetPreviewSummary() []*string
	SetRequestId(v string) *ModifyAIDBClusterModelResponseBody
	GetRequestId() *string
	SetServedModelNameChanged(v bool) *ModifyAIDBClusterModelResponseBody
	GetServedModelNameChanged() *bool
	SetTargetModelName(v string) *ModifyAIDBClusterModelResponseBody
	GetTargetModelName() *string
	SetTargetOssPath(v string) *ModifyAIDBClusterModelResponseBody
	GetTargetOssPath() *string
	SetTaskId(v int32) *ModifyAIDBClusterModelResponseBody
	GetTaskId() *int32
	SetTotalBatches(v int64) *ModifyAIDBClusterModelResponseBody
	GetTotalBatches() *int64
	SetTotalMsds(v int64) *ModifyAIDBClusterModelResponseBody
	GetTotalMsds() *int64
	SetUpdateStrategy(v string) *ModifyAIDBClusterModelResponseBody
	GetUpdateStrategy() *string
	SetWarnings(v []*string) *ModifyAIDBClusterModelResponseBody
	GetWarnings() []*string
	SetWorkerDiffs(v []*ModifyAIDBClusterModelResponseBodyWorkerDiffs) *ModifyAIDBClusterModelResponseBody
	GetWorkerDiffs() []*ModifyAIDBClusterModelResponseBodyWorkerDiffs
}

type ModifyAIDBClusterModelResponseBody struct {
	// Indicates whether the request is a dry run.
	//
	// example:
	//
	// true
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The list of container environment variable names removed in this change.
	EnvironmentVariableRemovals []*string `json:"EnvironmentVariableRemovals,omitempty" xml:"EnvironmentVariableRemovals,omitempty" type:"Repeated"`
	// The container environment variables added or updated in this change. The key is the variable name.
	EnvironmentVariableUpserts map[string]*string `json:"EnvironmentVariableUpserts,omitempty" xml:"EnvironmentVariableUpserts,omitempty"`
	// The list of fields changed in the head component in this update.
	HeadDiffs []*ModifyAIDBClusterModelResponseBodyHeadDiffs `json:"HeadDiffs,omitempty" xml:"HeadDiffs,omitempty" type:"Repeated"`
	// The model type of the instance.
	//
	// example:
	//
	// custom
	ModelType *string `json:"ModelType,omitempty" xml:"ModelType,omitempty"`
	// Indicates whether the existing head pod is preserved in this update.
	//
	// example:
	//
	// true
	PreserveHeadPod *bool `json:"PreserveHeadPod,omitempty" xml:"PreserveHeadPod,omitempty"`
	// The preview summary segments. This parameter is returned only when DryRun is set to true. The segments are displayed in the order they are returned.
	PreviewSummary []*string `json:"PreviewSummary,omitempty" xml:"PreviewSummary,omitempty" type:"Repeated"`
	// The request ID.
	//
	// example:
	//
	// 3AA6E0E4-1234-5678-90AB-1234567890AB
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the client-facing invocation name is modified in this change.
	//
	// example:
	//
	// false
	ServedModelNameChanged *bool `json:"ServedModelNameChanged,omitempty" xml:"ServedModelNameChanged,omitempty"`
	// The resolved name of the target model.
	//
	// example:
	//
	// Qwen3-32B
	TargetModelName *string `json:"TargetModelName,omitempty" xml:"TargetModelName,omitempty"`
	// The resolved target OSS path.
	//
	// example:
	//
	// /my-model-bucket/models/qwen3
	TargetOssPath *string `json:"TargetOssPath,omitempty" xml:"TargetOssPath,omitempty"`
	// The ID of the asynchronous task. This value is empty when DryRun is set to true.
	//
	// example:
	//
	// 123456
	TaskId *int32 `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The number of change batches.
	//
	// example:
	//
	// 1
	TotalBatches *int64 `json:"TotalBatches,omitempty" xml:"TotalBatches,omitempty"`
	// The number of affected model service instances.
	//
	// example:
	//
	// 2
	TotalMsds *int64 `json:"TotalMsds,omitempty" xml:"TotalMsds,omitempty"`
	// The strategy used for this model update.
	//
	// example:
	//
	// gatewayOnly
	UpdateStrategy *string `json:"UpdateStrategy,omitempty" xml:"UpdateStrategy,omitempty"`
	// The change warnings returned by the upstream service. The caller must display these warnings.
	Warnings []*string `json:"Warnings,omitempty" xml:"Warnings,omitempty" type:"Repeated"`
	// The list of fields changed in the worker component in this update.
	WorkerDiffs []*ModifyAIDBClusterModelResponseBodyWorkerDiffs `json:"WorkerDiffs,omitempty" xml:"WorkerDiffs,omitempty" type:"Repeated"`
}

func (s ModifyAIDBClusterModelResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyAIDBClusterModelResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyAIDBClusterModelResponseBody) GetDryRun() *bool {
	return s.DryRun
}

func (s *ModifyAIDBClusterModelResponseBody) GetEnvironmentVariableRemovals() []*string {
	return s.EnvironmentVariableRemovals
}

func (s *ModifyAIDBClusterModelResponseBody) GetEnvironmentVariableUpserts() map[string]*string {
	return s.EnvironmentVariableUpserts
}

func (s *ModifyAIDBClusterModelResponseBody) GetHeadDiffs() []*ModifyAIDBClusterModelResponseBodyHeadDiffs {
	return s.HeadDiffs
}

func (s *ModifyAIDBClusterModelResponseBody) GetModelType() *string {
	return s.ModelType
}

func (s *ModifyAIDBClusterModelResponseBody) GetPreserveHeadPod() *bool {
	return s.PreserveHeadPod
}

func (s *ModifyAIDBClusterModelResponseBody) GetPreviewSummary() []*string {
	return s.PreviewSummary
}

func (s *ModifyAIDBClusterModelResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyAIDBClusterModelResponseBody) GetServedModelNameChanged() *bool {
	return s.ServedModelNameChanged
}

func (s *ModifyAIDBClusterModelResponseBody) GetTargetModelName() *string {
	return s.TargetModelName
}

func (s *ModifyAIDBClusterModelResponseBody) GetTargetOssPath() *string {
	return s.TargetOssPath
}

func (s *ModifyAIDBClusterModelResponseBody) GetTaskId() *int32 {
	return s.TaskId
}

func (s *ModifyAIDBClusterModelResponseBody) GetTotalBatches() *int64 {
	return s.TotalBatches
}

func (s *ModifyAIDBClusterModelResponseBody) GetTotalMsds() *int64 {
	return s.TotalMsds
}

func (s *ModifyAIDBClusterModelResponseBody) GetUpdateStrategy() *string {
	return s.UpdateStrategy
}

func (s *ModifyAIDBClusterModelResponseBody) GetWarnings() []*string {
	return s.Warnings
}

func (s *ModifyAIDBClusterModelResponseBody) GetWorkerDiffs() []*ModifyAIDBClusterModelResponseBodyWorkerDiffs {
	return s.WorkerDiffs
}

func (s *ModifyAIDBClusterModelResponseBody) SetDryRun(v bool) *ModifyAIDBClusterModelResponseBody {
	s.DryRun = &v
	return s
}

func (s *ModifyAIDBClusterModelResponseBody) SetEnvironmentVariableRemovals(v []*string) *ModifyAIDBClusterModelResponseBody {
	s.EnvironmentVariableRemovals = v
	return s
}

func (s *ModifyAIDBClusterModelResponseBody) SetEnvironmentVariableUpserts(v map[string]*string) *ModifyAIDBClusterModelResponseBody {
	s.EnvironmentVariableUpserts = v
	return s
}

func (s *ModifyAIDBClusterModelResponseBody) SetHeadDiffs(v []*ModifyAIDBClusterModelResponseBodyHeadDiffs) *ModifyAIDBClusterModelResponseBody {
	s.HeadDiffs = v
	return s
}

func (s *ModifyAIDBClusterModelResponseBody) SetModelType(v string) *ModifyAIDBClusterModelResponseBody {
	s.ModelType = &v
	return s
}

func (s *ModifyAIDBClusterModelResponseBody) SetPreserveHeadPod(v bool) *ModifyAIDBClusterModelResponseBody {
	s.PreserveHeadPod = &v
	return s
}

func (s *ModifyAIDBClusterModelResponseBody) SetPreviewSummary(v []*string) *ModifyAIDBClusterModelResponseBody {
	s.PreviewSummary = v
	return s
}

func (s *ModifyAIDBClusterModelResponseBody) SetRequestId(v string) *ModifyAIDBClusterModelResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyAIDBClusterModelResponseBody) SetServedModelNameChanged(v bool) *ModifyAIDBClusterModelResponseBody {
	s.ServedModelNameChanged = &v
	return s
}

func (s *ModifyAIDBClusterModelResponseBody) SetTargetModelName(v string) *ModifyAIDBClusterModelResponseBody {
	s.TargetModelName = &v
	return s
}

func (s *ModifyAIDBClusterModelResponseBody) SetTargetOssPath(v string) *ModifyAIDBClusterModelResponseBody {
	s.TargetOssPath = &v
	return s
}

func (s *ModifyAIDBClusterModelResponseBody) SetTaskId(v int32) *ModifyAIDBClusterModelResponseBody {
	s.TaskId = &v
	return s
}

func (s *ModifyAIDBClusterModelResponseBody) SetTotalBatches(v int64) *ModifyAIDBClusterModelResponseBody {
	s.TotalBatches = &v
	return s
}

func (s *ModifyAIDBClusterModelResponseBody) SetTotalMsds(v int64) *ModifyAIDBClusterModelResponseBody {
	s.TotalMsds = &v
	return s
}

func (s *ModifyAIDBClusterModelResponseBody) SetUpdateStrategy(v string) *ModifyAIDBClusterModelResponseBody {
	s.UpdateStrategy = &v
	return s
}

func (s *ModifyAIDBClusterModelResponseBody) SetWarnings(v []*string) *ModifyAIDBClusterModelResponseBody {
	s.Warnings = v
	return s
}

func (s *ModifyAIDBClusterModelResponseBody) SetWorkerDiffs(v []*ModifyAIDBClusterModelResponseBodyWorkerDiffs) *ModifyAIDBClusterModelResponseBody {
	s.WorkerDiffs = v
	return s
}

func (s *ModifyAIDBClusterModelResponseBody) Validate() error {
	if s.HeadDiffs != nil {
		for _, item := range s.HeadDiffs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.WorkerDiffs != nil {
		for _, item := range s.WorkerDiffs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ModifyAIDBClusterModelResponseBodyHeadDiffs struct {
	// The name of the changed field.
	//
	// example:
	//
	// ModelParams
	Field *string `json:"Field,omitempty" xml:"Field,omitempty"`
	// The field value after the change.
	//
	// example:
	//
	// 32768
	NewValue *string `json:"NewValue,omitempty" xml:"NewValue,omitempty"`
	// The field value before the change.
	//
	// example:
	//
	// 16384
	OldValue *string `json:"OldValue,omitempty" xml:"OldValue,omitempty"`
}

func (s ModifyAIDBClusterModelResponseBodyHeadDiffs) String() string {
	return dara.Prettify(s)
}

func (s ModifyAIDBClusterModelResponseBodyHeadDiffs) GoString() string {
	return s.String()
}

func (s *ModifyAIDBClusterModelResponseBodyHeadDiffs) GetField() *string {
	return s.Field
}

func (s *ModifyAIDBClusterModelResponseBodyHeadDiffs) GetNewValue() *string {
	return s.NewValue
}

func (s *ModifyAIDBClusterModelResponseBodyHeadDiffs) GetOldValue() *string {
	return s.OldValue
}

func (s *ModifyAIDBClusterModelResponseBodyHeadDiffs) SetField(v string) *ModifyAIDBClusterModelResponseBodyHeadDiffs {
	s.Field = &v
	return s
}

func (s *ModifyAIDBClusterModelResponseBodyHeadDiffs) SetNewValue(v string) *ModifyAIDBClusterModelResponseBodyHeadDiffs {
	s.NewValue = &v
	return s
}

func (s *ModifyAIDBClusterModelResponseBodyHeadDiffs) SetOldValue(v string) *ModifyAIDBClusterModelResponseBodyHeadDiffs {
	s.OldValue = &v
	return s
}

func (s *ModifyAIDBClusterModelResponseBodyHeadDiffs) Validate() error {
	return dara.Validate(s)
}

type ModifyAIDBClusterModelResponseBodyWorkerDiffs struct {
	// The name of the changed field.
	//
	// example:
	//
	// ModelParams
	Field *string `json:"Field,omitempty" xml:"Field,omitempty"`
	// The field value after the change.
	//
	// example:
	//
	// 32768
	NewValue *string `json:"NewValue,omitempty" xml:"NewValue,omitempty"`
	// The field value before the change.
	//
	// example:
	//
	// 16384
	OldValue *string `json:"OldValue,omitempty" xml:"OldValue,omitempty"`
}

func (s ModifyAIDBClusterModelResponseBodyWorkerDiffs) String() string {
	return dara.Prettify(s)
}

func (s ModifyAIDBClusterModelResponseBodyWorkerDiffs) GoString() string {
	return s.String()
}

func (s *ModifyAIDBClusterModelResponseBodyWorkerDiffs) GetField() *string {
	return s.Field
}

func (s *ModifyAIDBClusterModelResponseBodyWorkerDiffs) GetNewValue() *string {
	return s.NewValue
}

func (s *ModifyAIDBClusterModelResponseBodyWorkerDiffs) GetOldValue() *string {
	return s.OldValue
}

func (s *ModifyAIDBClusterModelResponseBodyWorkerDiffs) SetField(v string) *ModifyAIDBClusterModelResponseBodyWorkerDiffs {
	s.Field = &v
	return s
}

func (s *ModifyAIDBClusterModelResponseBodyWorkerDiffs) SetNewValue(v string) *ModifyAIDBClusterModelResponseBodyWorkerDiffs {
	s.NewValue = &v
	return s
}

func (s *ModifyAIDBClusterModelResponseBodyWorkerDiffs) SetOldValue(v string) *ModifyAIDBClusterModelResponseBodyWorkerDiffs {
	s.OldValue = &v
	return s
}

func (s *ModifyAIDBClusterModelResponseBodyWorkerDiffs) Validate() error {
	return dara.Validate(s)
}
