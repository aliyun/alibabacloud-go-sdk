// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iVerifyCheckInstanceResultRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCheckId(v int64) *VerifyCheckInstanceResultRequest
	GetCheckId() *int64
	SetCheckIds(v []*int64) *VerifyCheckInstanceResultRequest
	GetCheckIds() []*int64
	SetClientToken(v string) *VerifyCheckInstanceResultRequest
	GetClientToken() *string
	SetDryRun(v bool) *VerifyCheckInstanceResultRequest
	GetDryRun() *bool
	SetInstanceIds(v []*string) *VerifyCheckInstanceResultRequest
	GetInstanceIds() []*string
	SetResourceDirectoryAccountId(v int64) *VerifyCheckInstanceResultRequest
	GetResourceDirectoryAccountId() *int64
	SetTaskSource(v string) *VerifyCheckInstanceResultRequest
	GetTaskSource() *string
}

type VerifyCheckInstanceResultRequest struct {
	// The ID of the check item.
	//
	// > You can call the [ListCheckResult](~~ListCheckResult~~) operation to obtain the check item ID.
	//
	// example:
	//
	// 16
	CheckId *int64 `json:"CheckId,omitempty" xml:"CheckId,omitempty"`
	// The list of check item IDs.
	CheckIds []*int64 `json:"CheckIds,omitempty" xml:"CheckIds,omitempty" type:"Repeated"`
	// The client token that is used to ensure the idempotence of the request. You can use the client to generate the token. The token can be up to 64 characters in length.
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-42665544****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform a dry run on the request. Valid values:
	//
	// - true: performs a dry run without executing the actual operation.
	//
	// - false: executes the actual operation.
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The list of instance IDs of the assets affected by the check item.
	//
	// Note: This parameter is actually required. If it is not provided, the API returns a 400 error (Code: -101).
	InstanceIds []*string `json:"InstanceIds,omitempty" xml:"InstanceIds,omitempty" type:"Repeated"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud accounts).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source of the task. Valid values:
	//
	// - **YAO_CHI**: ApsaraDB console.
	//
	// example:
	//
	// YAO_CHI
	TaskSource *string `json:"TaskSource,omitempty" xml:"TaskSource,omitempty"`
}

func (s VerifyCheckInstanceResultRequest) String() string {
	return dara.Prettify(s)
}

func (s VerifyCheckInstanceResultRequest) GoString() string {
	return s.String()
}

func (s *VerifyCheckInstanceResultRequest) GetCheckId() *int64 {
	return s.CheckId
}

func (s *VerifyCheckInstanceResultRequest) GetCheckIds() []*int64 {
	return s.CheckIds
}

func (s *VerifyCheckInstanceResultRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *VerifyCheckInstanceResultRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *VerifyCheckInstanceResultRequest) GetInstanceIds() []*string {
	return s.InstanceIds
}

func (s *VerifyCheckInstanceResultRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *VerifyCheckInstanceResultRequest) GetTaskSource() *string {
	return s.TaskSource
}

func (s *VerifyCheckInstanceResultRequest) SetCheckId(v int64) *VerifyCheckInstanceResultRequest {
	s.CheckId = &v
	return s
}

func (s *VerifyCheckInstanceResultRequest) SetCheckIds(v []*int64) *VerifyCheckInstanceResultRequest {
	s.CheckIds = v
	return s
}

func (s *VerifyCheckInstanceResultRequest) SetClientToken(v string) *VerifyCheckInstanceResultRequest {
	s.ClientToken = &v
	return s
}

func (s *VerifyCheckInstanceResultRequest) SetDryRun(v bool) *VerifyCheckInstanceResultRequest {
	s.DryRun = &v
	return s
}

func (s *VerifyCheckInstanceResultRequest) SetInstanceIds(v []*string) *VerifyCheckInstanceResultRequest {
	s.InstanceIds = v
	return s
}

func (s *VerifyCheckInstanceResultRequest) SetResourceDirectoryAccountId(v int64) *VerifyCheckInstanceResultRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *VerifyCheckInstanceResultRequest) SetTaskSource(v string) *VerifyCheckInstanceResultRequest {
	s.TaskSource = &v
	return s
}

func (s *VerifyCheckInstanceResultRequest) Validate() error {
	return dara.Validate(s)
}
