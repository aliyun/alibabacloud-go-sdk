// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRunPipelineRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBackfill(v *RunPipelineRequestBackfill) *RunPipelineRequest
	GetBackfill() *RunPipelineRequestBackfill
	SetFromTime(v int64) *RunPipelineRequest
	GetFromTime() *int64
	SetOutput(v *RunPipelineRequestOutput) *RunPipelineRequest
	GetOutput() *RunPipelineRequestOutput
	SetToTime(v int64) *RunPipelineRequest
	GetToTime() *int64
}

type RunPipelineRequest struct {
	// The backfill configuration. If provided, you must specify a start time and an end time, with a maximum span of 30 days. If omitted, the standard run semantics apply.
	Backfill *RunPipelineRequestBackfill `json:"backfill,omitempty" xml:"backfill,omitempty" type:"Struct"`
	// The start time of the data processing window in UNIX seconds. This parameter is required for SQL pipelines and time window-based WorkItem sources. It can be omitted for checkpoint-based WorkItem sources such as Dataset and Logstore Pull.
	//
	// example:
	//
	// 1735660800
	FromTime *int64 `json:"fromTime,omitempty" xml:"fromTime,omitempty"`
	// The output control settings. SQL pipelines support overriding these settings. WorkItem pipelines use the saved sink configurations and must keep the default values.
	Output *RunPipelineRequestOutput `json:"output,omitempty" xml:"output,omitempty" type:"Struct"`
	// The end time of the data processing window in UNIX seconds. This parameter must be provided together with fromTime and must be greater than fromTime when a time window is applicable. It can be omitted for checkpoint-based WorkItem sources.
	//
	// example:
	//
	// 1735747200
	ToTime *int64 `json:"toTime,omitempty" xml:"toTime,omitempty"`
}

func (s RunPipelineRequest) String() string {
	return dara.Prettify(s)
}

func (s RunPipelineRequest) GoString() string {
	return s.String()
}

func (s *RunPipelineRequest) GetBackfill() *RunPipelineRequestBackfill {
	return s.Backfill
}

func (s *RunPipelineRequest) GetFromTime() *int64 {
	return s.FromTime
}

func (s *RunPipelineRequest) GetOutput() *RunPipelineRequestOutput {
	return s.Output
}

func (s *RunPipelineRequest) GetToTime() *int64 {
	return s.ToTime
}

func (s *RunPipelineRequest) SetBackfill(v *RunPipelineRequestBackfill) *RunPipelineRequest {
	s.Backfill = v
	return s
}

func (s *RunPipelineRequest) SetFromTime(v int64) *RunPipelineRequest {
	s.FromTime = &v
	return s
}

func (s *RunPipelineRequest) SetOutput(v *RunPipelineRequestOutput) *RunPipelineRequest {
	s.Output = v
	return s
}

func (s *RunPipelineRequest) SetToTime(v int64) *RunPipelineRequest {
	s.ToTime = &v
	return s
}

func (s *RunPipelineRequest) Validate() error {
	if s.Backfill != nil {
		if err := s.Backfill.Validate(); err != nil {
			return err
		}
	}
	if s.Output != nil {
		if err := s.Output.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type RunPipelineRequestBackfill struct {
	// The UUID v4 for this confirmation, shared across all windows.
	//
	// example:
	//
	// e806cf4b-3548-45cc-9404-0f1567aa2147
	BackfillId *string `json:"backfillId,omitempty" xml:"backfillId,omitempty"`
	// The UUID v4 for single-window submission, which remains unchanged during network retries.
	//
	// example:
	//
	// 239ec39b-ed3a-42ba-b41a-56034edc82d6
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
	// The saved pipeline version confirmed by the user.
	//
	// example:
	//
	// 2
	ExpectedVersion *int32 `json:"expectedVersion,omitempty" xml:"expectedVersion,omitempty"`
	// The business key columns used to match the original table. You must select at least one column. Records are considered identical only if the values of all selected columns are the same.
	KeyColumns []*string `json:"keyColumns,omitempty" xml:"keyColumns,omitempty" type:"Repeated"`
	// The conflict resolution policy for business keys. Valid values:
	//
	// - SkipExisting: Skips existing records.
	//
	// - UpdateExisting: Updates only the changed writable columns when the business key uniquely matches.
	//
	// Both policies insert missing records. Default value: SkipExisting. When overwriting, you must retain at least one updatable non-business key field.
	//
	// example:
	//
	// SkipExisting
	OnConflict *string `json:"onConflict,omitempty" xml:"onConflict,omitempty"`
}

func (s RunPipelineRequestBackfill) String() string {
	return dara.Prettify(s)
}

func (s RunPipelineRequestBackfill) GoString() string {
	return s.String()
}

func (s *RunPipelineRequestBackfill) GetBackfillId() *string {
	return s.BackfillId
}

func (s *RunPipelineRequestBackfill) GetClientToken() *string {
	return s.ClientToken
}

func (s *RunPipelineRequestBackfill) GetExpectedVersion() *int32 {
	return s.ExpectedVersion
}

func (s *RunPipelineRequestBackfill) GetKeyColumns() []*string {
	return s.KeyColumns
}

func (s *RunPipelineRequestBackfill) GetOnConflict() *string {
	return s.OnConflict
}

func (s *RunPipelineRequestBackfill) SetBackfillId(v string) *RunPipelineRequestBackfill {
	s.BackfillId = &v
	return s
}

func (s *RunPipelineRequestBackfill) SetClientToken(v string) *RunPipelineRequestBackfill {
	s.ClientToken = &v
	return s
}

func (s *RunPipelineRequestBackfill) SetExpectedVersion(v int32) *RunPipelineRequestBackfill {
	s.ExpectedVersion = &v
	return s
}

func (s *RunPipelineRequestBackfill) SetKeyColumns(v []*string) *RunPipelineRequestBackfill {
	s.KeyColumns = v
	return s
}

func (s *RunPipelineRequestBackfill) SetOnConflict(v string) *RunPipelineRequestBackfill {
	s.OnConflict = &v
	return s
}

func (s *RunPipelineRequestBackfill) Validate() error {
	return dara.Validate(s)
}

type RunPipelineRequestOutput struct {
	// Specifies whether to write data to the destination dataset. Default value: true.
	//
	// example:
	//
	// true
	Dataset *bool `json:"dataset,omitempty" xml:"dataset,omitempty"`
	// Specifies whether to return inline results in the response. Default value: false.
	//
	// example:
	//
	// false
	Inline *bool `json:"inline,omitempty" xml:"inline,omitempty"`
}

func (s RunPipelineRequestOutput) String() string {
	return dara.Prettify(s)
}

func (s RunPipelineRequestOutput) GoString() string {
	return s.String()
}

func (s *RunPipelineRequestOutput) GetDataset() *bool {
	return s.Dataset
}

func (s *RunPipelineRequestOutput) GetInline() *bool {
	return s.Inline
}

func (s *RunPipelineRequestOutput) SetDataset(v bool) *RunPipelineRequestOutput {
	s.Dataset = &v
	return s
}

func (s *RunPipelineRequestOutput) SetInline(v bool) *RunPipelineRequestOutput {
	s.Inline = &v
	return s
}

func (s *RunPipelineRequestOutput) Validate() error {
	return dara.Validate(s)
}
