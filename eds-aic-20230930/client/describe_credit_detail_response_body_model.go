// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCreditDetailResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *DescribeCreditDetailResponseBodyData) *DescribeCreditDetailResponseBody
	GetData() *DescribeCreditDetailResponseBodyData
	SetRequestId(v string) *DescribeCreditDetailResponseBody
	GetRequestId() *string
}

type DescribeCreditDetailResponseBody struct {
	// The result object.
	Data *DescribeCreditDetailResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeCreditDetailResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeCreditDetailResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeCreditDetailResponseBody) GetData() *DescribeCreditDetailResponseBodyData {
	return s.Data
}

func (s *DescribeCreditDetailResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeCreditDetailResponseBody) SetData(v *DescribeCreditDetailResponseBodyData) *DescribeCreditDetailResponseBody {
	s.Data = v
	return s
}

func (s *DescribeCreditDetailResponseBody) SetRequestId(v string) *DescribeCreditDetailResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeCreditDetailResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeCreditDetailResponseBodyData struct {
	// The credit change details.
	Details []*DescribeCreditDetailResponseBodyDataDetails `json:"Details,omitempty" xml:"Details,omitempty" type:"Repeated"`
	// The token for the next query.
	//
	// example:
	//
	// AAAAAV3MpHK1AP0pfERHZN5pu6kU+SQXzm0H9mu/FiSc****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The page number. Default value: 1.
	//
	// example:
	//
	// 1
	PageNum *int32 `json:"PageNum,omitempty" xml:"PageNum,omitempty"`
	// The number of entries to return per page. Default value: 10. Maximum value: 100.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of records.
	//
	// example:
	//
	// 100
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
	// The total credit change.
	//
	// example:
	//
	// 100
	TotalCreditChange *string `json:"TotalCreditChange,omitempty" xml:"TotalCreditChange,omitempty"`
}

func (s DescribeCreditDetailResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DescribeCreditDetailResponseBodyData) GoString() string {
	return s.String()
}

func (s *DescribeCreditDetailResponseBodyData) GetDetails() []*DescribeCreditDetailResponseBodyDataDetails {
	return s.Details
}

func (s *DescribeCreditDetailResponseBodyData) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeCreditDetailResponseBodyData) GetPageNum() *int32 {
	return s.PageNum
}

func (s *DescribeCreditDetailResponseBodyData) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeCreditDetailResponseBodyData) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeCreditDetailResponseBodyData) GetTotalCreditChange() *string {
	return s.TotalCreditChange
}

func (s *DescribeCreditDetailResponseBodyData) SetDetails(v []*DescribeCreditDetailResponseBodyDataDetails) *DescribeCreditDetailResponseBodyData {
	s.Details = v
	return s
}

func (s *DescribeCreditDetailResponseBodyData) SetNextToken(v string) *DescribeCreditDetailResponseBodyData {
	s.NextToken = &v
	return s
}

func (s *DescribeCreditDetailResponseBodyData) SetPageNum(v int32) *DescribeCreditDetailResponseBodyData {
	s.PageNum = &v
	return s
}

func (s *DescribeCreditDetailResponseBodyData) SetPageSize(v int32) *DescribeCreditDetailResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *DescribeCreditDetailResponseBodyData) SetTotalCount(v int32) *DescribeCreditDetailResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *DescribeCreditDetailResponseBodyData) SetTotalCreditChange(v string) *DescribeCreditDetailResponseBodyData {
	s.TotalCreditChange = &v
	return s
}

func (s *DescribeCreditDetailResponseBodyData) Validate() error {
	if s.Details != nil {
		for _, item := range s.Details {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeCreditDetailResponseBodyDataDetails struct {
	// The agent type. This field is populated only when querying by a single agent type.
	//
	// example:
	//
	// cloudphone_enterprise
	AgentType *string `json:"AgentType,omitempty" xml:"AgentType,omitempty"`
	// The API key name.
	//
	// example:
	//
	// default
	ApiKeyName *string `json:"ApiKeyName,omitempty" xml:"ApiKeyName,omitempty"`
	// The number of cached tokens.
	//
	// example:
	//
	// 50
	CachedTokens *int64 `json:"CachedTokens,omitempty" xml:"CachedTokens,omitempty"`
	// The time when the change occurred. The time is in UTC and follows the ISO 8601 standard.
	//
	// example:
	//
	// 2026-06-30T08:14:02Z
	ChangeTime *string `json:"ChangeTime,omitempty" xml:"ChangeTime,omitempty"`
	// The credit change.
	//
	// example:
	//
	// 0.7637
	CreditChange *string `json:"CreditChange,omitempty" xml:"CreditChange,omitempty"`
	// The task description.
	//
	// example:
	//
	// Open Xiaohongshu
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The model inference duration, in milliseconds.
	//
	// example:
	//
	// 3000
	DurationMs *int64 `json:"DurationMs,omitempty" xml:"DurationMs,omitempty"`
	// The number of input tokens.
	//
	// example:
	//
	// 100
	InputTokens *int64 `json:"InputTokens,omitempty" xml:"InputTokens,omitempty"`
	// The instance ID.
	//
	// example:
	//
	// acp-12oe0l75vl7o5****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The instance name.
	//
	// example:
	//
	// my-instance
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
	// The model ID.
	//
	// example:
	//
	// qwen-max
	ModelId *string `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The number of output tokens.
	//
	// example:
	//
	// 200
	OutputTokens *int64 `json:"OutputTokens,omitempty" xml:"OutputTokens,omitempty"`
	// The credit or package ID.
	//
	// example:
	//
	// cmag-0c1g77wjljl9h****
	PackageId *string `json:"PackageId,omitempty" xml:"PackageId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 1A923337-44D9-5CAD-B2A5-4B9E6628B1C8
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The globally unique task ID.
	//
	// example:
	//
	// t-1fr0k51pozyr5****
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The total number of tokens.
	//
	// example:
	//
	// 350
	TotalTokens *int64 `json:"TotalTokens,omitempty" xml:"TotalTokens,omitempty"`
	// The first token response time, in milliseconds.
	//
	// example:
	//
	// 500
	TtftMs *int64 `json:"TtftMs,omitempty" xml:"TtftMs,omitempty"`
	// The user data disk ID. This field is returned for dual-disk instances when details are aggregated by disk, and is empty for single-disk instances.
	//
	// example:
	//
	// cpd-5hh4a31emkt6u****
	UserDiskId *string `json:"UserDiskId,omitempty" xml:"UserDiskId,omitempty"`
}

func (s DescribeCreditDetailResponseBodyDataDetails) String() string {
	return dara.Prettify(s)
}

func (s DescribeCreditDetailResponseBodyDataDetails) GoString() string {
	return s.String()
}

func (s *DescribeCreditDetailResponseBodyDataDetails) GetAgentType() *string {
	return s.AgentType
}

func (s *DescribeCreditDetailResponseBodyDataDetails) GetApiKeyName() *string {
	return s.ApiKeyName
}

func (s *DescribeCreditDetailResponseBodyDataDetails) GetCachedTokens() *int64 {
	return s.CachedTokens
}

func (s *DescribeCreditDetailResponseBodyDataDetails) GetChangeTime() *string {
	return s.ChangeTime
}

func (s *DescribeCreditDetailResponseBodyDataDetails) GetCreditChange() *string {
	return s.CreditChange
}

func (s *DescribeCreditDetailResponseBodyDataDetails) GetDescription() *string {
	return s.Description
}

func (s *DescribeCreditDetailResponseBodyDataDetails) GetDurationMs() *int64 {
	return s.DurationMs
}

func (s *DescribeCreditDetailResponseBodyDataDetails) GetInputTokens() *int64 {
	return s.InputTokens
}

func (s *DescribeCreditDetailResponseBodyDataDetails) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeCreditDetailResponseBodyDataDetails) GetInstanceName() *string {
	return s.InstanceName
}

func (s *DescribeCreditDetailResponseBodyDataDetails) GetModelId() *string {
	return s.ModelId
}

func (s *DescribeCreditDetailResponseBodyDataDetails) GetOutputTokens() *int64 {
	return s.OutputTokens
}

func (s *DescribeCreditDetailResponseBodyDataDetails) GetPackageId() *string {
	return s.PackageId
}

func (s *DescribeCreditDetailResponseBodyDataDetails) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeCreditDetailResponseBodyDataDetails) GetTaskId() *string {
	return s.TaskId
}

func (s *DescribeCreditDetailResponseBodyDataDetails) GetTotalTokens() *int64 {
	return s.TotalTokens
}

func (s *DescribeCreditDetailResponseBodyDataDetails) GetTtftMs() *int64 {
	return s.TtftMs
}

func (s *DescribeCreditDetailResponseBodyDataDetails) GetUserDiskId() *string {
	return s.UserDiskId
}

func (s *DescribeCreditDetailResponseBodyDataDetails) SetAgentType(v string) *DescribeCreditDetailResponseBodyDataDetails {
	s.AgentType = &v
	return s
}

func (s *DescribeCreditDetailResponseBodyDataDetails) SetApiKeyName(v string) *DescribeCreditDetailResponseBodyDataDetails {
	s.ApiKeyName = &v
	return s
}

func (s *DescribeCreditDetailResponseBodyDataDetails) SetCachedTokens(v int64) *DescribeCreditDetailResponseBodyDataDetails {
	s.CachedTokens = &v
	return s
}

func (s *DescribeCreditDetailResponseBodyDataDetails) SetChangeTime(v string) *DescribeCreditDetailResponseBodyDataDetails {
	s.ChangeTime = &v
	return s
}

func (s *DescribeCreditDetailResponseBodyDataDetails) SetCreditChange(v string) *DescribeCreditDetailResponseBodyDataDetails {
	s.CreditChange = &v
	return s
}

func (s *DescribeCreditDetailResponseBodyDataDetails) SetDescription(v string) *DescribeCreditDetailResponseBodyDataDetails {
	s.Description = &v
	return s
}

func (s *DescribeCreditDetailResponseBodyDataDetails) SetDurationMs(v int64) *DescribeCreditDetailResponseBodyDataDetails {
	s.DurationMs = &v
	return s
}

func (s *DescribeCreditDetailResponseBodyDataDetails) SetInputTokens(v int64) *DescribeCreditDetailResponseBodyDataDetails {
	s.InputTokens = &v
	return s
}

func (s *DescribeCreditDetailResponseBodyDataDetails) SetInstanceId(v string) *DescribeCreditDetailResponseBodyDataDetails {
	s.InstanceId = &v
	return s
}

func (s *DescribeCreditDetailResponseBodyDataDetails) SetInstanceName(v string) *DescribeCreditDetailResponseBodyDataDetails {
	s.InstanceName = &v
	return s
}

func (s *DescribeCreditDetailResponseBodyDataDetails) SetModelId(v string) *DescribeCreditDetailResponseBodyDataDetails {
	s.ModelId = &v
	return s
}

func (s *DescribeCreditDetailResponseBodyDataDetails) SetOutputTokens(v int64) *DescribeCreditDetailResponseBodyDataDetails {
	s.OutputTokens = &v
	return s
}

func (s *DescribeCreditDetailResponseBodyDataDetails) SetPackageId(v string) *DescribeCreditDetailResponseBodyDataDetails {
	s.PackageId = &v
	return s
}

func (s *DescribeCreditDetailResponseBodyDataDetails) SetRequestId(v string) *DescribeCreditDetailResponseBodyDataDetails {
	s.RequestId = &v
	return s
}

func (s *DescribeCreditDetailResponseBodyDataDetails) SetTaskId(v string) *DescribeCreditDetailResponseBodyDataDetails {
	s.TaskId = &v
	return s
}

func (s *DescribeCreditDetailResponseBodyDataDetails) SetTotalTokens(v int64) *DescribeCreditDetailResponseBodyDataDetails {
	s.TotalTokens = &v
	return s
}

func (s *DescribeCreditDetailResponseBodyDataDetails) SetTtftMs(v int64) *DescribeCreditDetailResponseBodyDataDetails {
	s.TtftMs = &v
	return s
}

func (s *DescribeCreditDetailResponseBodyDataDetails) SetUserDiskId(v string) *DescribeCreditDetailResponseBodyDataDetails {
	s.UserDiskId = &v
	return s
}

func (s *DescribeCreditDetailResponseBodyDataDetails) Validate() error {
	return dara.Validate(s)
}
