// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitAnalysisJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAnalysisConfig(v string) *SubmitAnalysisJobRequest
	GetAnalysisConfig() *string
	SetInput(v string) *SubmitAnalysisJobRequest
	GetInput() *string
	SetOwnerAccount(v string) *SubmitAnalysisJobRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *SubmitAnalysisJobRequest
	GetOwnerId() *int64
	SetPipelineId(v string) *SubmitAnalysisJobRequest
	GetPipelineId() *string
	SetPriority(v string) *SubmitAnalysisJobRequest
	GetPriority() *string
	SetResourceOwnerAccount(v string) *SubmitAnalysisJobRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *SubmitAnalysisJobRequest
	GetResourceOwnerId() *int64
	SetUserData(v string) *SubmitAnalysisJobRequest
	GetUserData() *string
}

type SubmitAnalysisJobRequest struct {
	// The configuration of the template analysis job. Set the parameters as needed. For more information, see [Parameter details](https://help.aliyun.com/document_detail/29253.html).
	//
	// example:
	//
	// {"QualityControl":{"RateQuality":25,"MethodStreaming":"network"}}
	AnalysisConfig *string `json:"AnalysisConfig,omitempty" xml:"AnalysisConfig,omitempty"`
	// The job input, which is a JSON object. You must grant the read permissions on the bucket to ApsaraVideo Media Processing on the bucket authorization page in the OSS console. For more information, see [Parameter details](https://help.aliyun.com/document_detail/29253.html).
	//
	// > The region of the OSS bucket must be the same as the region of MPS.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"Bucket":"example-bucket","Location":"oss-cn-hangzhou","Object":"example.flv"}
	Input        *string `json:"Input,omitempty" xml:"Input,omitempty"`
	OwnerAccount *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId      *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The ID of the MPS queue. You can view the ID by choosing **MPS Console*	- > **Global Settings*	- > **Pipelines**. If asynchronous notification is required, make sure that an available message topic is bound to this MPS queue.
	//
	// This parameter is required.
	//
	// example:
	//
	// bb558c1cc25b45309aab5be44d19****
	PipelineId *string `json:"PipelineId,omitempty" xml:"PipelineId,omitempty"`
	// The transcoding priority of the job in its corresponding MPS queue.
	//
	// - Valid values: **[1,10\]**. A value of 10 indicates the highest priority.
	//
	// - Default value: **6**.
	//
	// example:
	//
	// 10
	Priority             *string `json:"Priority,omitempty" xml:"Priority,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The custom user data. It can contain Chinese and English characters, digits, and hyphens (-). It cannot start with a special character. The maximum length is 1,024 bytes.
	//
	// example:
	//
	// testid-001
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s SubmitAnalysisJobRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitAnalysisJobRequest) GoString() string {
	return s.String()
}

func (s *SubmitAnalysisJobRequest) GetAnalysisConfig() *string {
	return s.AnalysisConfig
}

func (s *SubmitAnalysisJobRequest) GetInput() *string {
	return s.Input
}

func (s *SubmitAnalysisJobRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *SubmitAnalysisJobRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *SubmitAnalysisJobRequest) GetPipelineId() *string {
	return s.PipelineId
}

func (s *SubmitAnalysisJobRequest) GetPriority() *string {
	return s.Priority
}

func (s *SubmitAnalysisJobRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *SubmitAnalysisJobRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *SubmitAnalysisJobRequest) GetUserData() *string {
	return s.UserData
}

func (s *SubmitAnalysisJobRequest) SetAnalysisConfig(v string) *SubmitAnalysisJobRequest {
	s.AnalysisConfig = &v
	return s
}

func (s *SubmitAnalysisJobRequest) SetInput(v string) *SubmitAnalysisJobRequest {
	s.Input = &v
	return s
}

func (s *SubmitAnalysisJobRequest) SetOwnerAccount(v string) *SubmitAnalysisJobRequest {
	s.OwnerAccount = &v
	return s
}

func (s *SubmitAnalysisJobRequest) SetOwnerId(v int64) *SubmitAnalysisJobRequest {
	s.OwnerId = &v
	return s
}

func (s *SubmitAnalysisJobRequest) SetPipelineId(v string) *SubmitAnalysisJobRequest {
	s.PipelineId = &v
	return s
}

func (s *SubmitAnalysisJobRequest) SetPriority(v string) *SubmitAnalysisJobRequest {
	s.Priority = &v
	return s
}

func (s *SubmitAnalysisJobRequest) SetResourceOwnerAccount(v string) *SubmitAnalysisJobRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *SubmitAnalysisJobRequest) SetResourceOwnerId(v int64) *SubmitAnalysisJobRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *SubmitAnalysisJobRequest) SetUserData(v string) *SubmitAnalysisJobRequest {
	s.UserData = &v
	return s
}

func (s *SubmitAnalysisJobRequest) Validate() error {
	return dara.Validate(s)
}
