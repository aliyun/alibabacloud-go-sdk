// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSasTrialShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CreateSasTrialShrinkRequest
	GetClientToken() *string
	SetDryRun(v bool) *CreateSasTrialShrinkRequest
	GetDryRun() *bool
	SetFromEcs(v bool) *CreateSasTrialShrinkRequest
	GetFromEcs() *bool
	SetLang(v string) *CreateSasTrialShrinkRequest
	GetLang() *string
	SetRequestFormShrink(v string) *CreateSasTrialShrinkRequest
	GetRequestFormShrink() *string
	SetResourceDirectoryAccountId(v int64) *CreateSasTrialShrinkRequest
	GetResourceDirectoryAccountId() *int64
	SetTryType(v int32) *CreateSasTrialShrinkRequest
	GetTryType() *int32
	SetTryVersion(v int32) *CreateSasTrialShrinkRequest
	GetTryVersion() *int32
}

type CreateSasTrialShrinkRequest struct {
	// The client token that is used to ensure the idempotence of the request. You can use different tokens for different requests. The token can contain only ASCII characters and cannot exceed 64 characters in length.
	//
	// example:
	//
	// 02fb3da4-130e-11e9-8e44-0016e04115b
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform a dry run on the request. A value of true indicates that only the request is checked and no actual operation is performed. A value of false indicates that the request is normally executed. Default value: false. When DryRun is set to true, the trial eligibility of the account is still verified. If the trial conditions are not met, the error code -501 may still be returned.
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// Specifies whether the request is initiated from the ECS console. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// example:
	//
	// true
	FromEcs *bool `json:"FromEcs,omitempty" xml:"FromEcs,omitempty"`
	// The language of the request and response. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The reason for applying for the trial. You must provide a reason for a second trial.
	RequestFormShrink *string `json:"RequestForm,omitempty" xml:"RequestForm,omitempty"`
	// The member accounts ID (Alibaba Cloud account) in the resource folder.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The trial type. Valid values:
	//
	// - **0**: Trial not allowed.
	//
	// - **1**: First trial.
	//
	// - **2**: Second trial.
	//
	// > Call the [GetCanTrySas](https://help.aliyun.com/document_detail/2623574.html) operation to obtain this parameter. You can enable the trial only when this value is not 0.
	//
	// example:
	//
	// 1
	TryType *int32 `json:"TryType,omitempty" xml:"TryType,omitempty"`
	// The trial edition. Valid values:
	//
	// - **3**: Enterprise Edition.
	//
	// - **7**: Ultimate Edition.
	//
	// > Call the [GetCanTrySas](https://help.aliyun.com/document_detail/2623574.html) operation to obtain this parameter.
	//
	// example:
	//
	// 7
	TryVersion *int32 `json:"TryVersion,omitempty" xml:"TryVersion,omitempty"`
}

func (s CreateSasTrialShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateSasTrialShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateSasTrialShrinkRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateSasTrialShrinkRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *CreateSasTrialShrinkRequest) GetFromEcs() *bool {
	return s.FromEcs
}

func (s *CreateSasTrialShrinkRequest) GetLang() *string {
	return s.Lang
}

func (s *CreateSasTrialShrinkRequest) GetRequestFormShrink() *string {
	return s.RequestFormShrink
}

func (s *CreateSasTrialShrinkRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *CreateSasTrialShrinkRequest) GetTryType() *int32 {
	return s.TryType
}

func (s *CreateSasTrialShrinkRequest) GetTryVersion() *int32 {
	return s.TryVersion
}

func (s *CreateSasTrialShrinkRequest) SetClientToken(v string) *CreateSasTrialShrinkRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateSasTrialShrinkRequest) SetDryRun(v bool) *CreateSasTrialShrinkRequest {
	s.DryRun = &v
	return s
}

func (s *CreateSasTrialShrinkRequest) SetFromEcs(v bool) *CreateSasTrialShrinkRequest {
	s.FromEcs = &v
	return s
}

func (s *CreateSasTrialShrinkRequest) SetLang(v string) *CreateSasTrialShrinkRequest {
	s.Lang = &v
	return s
}

func (s *CreateSasTrialShrinkRequest) SetRequestFormShrink(v string) *CreateSasTrialShrinkRequest {
	s.RequestFormShrink = &v
	return s
}

func (s *CreateSasTrialShrinkRequest) SetResourceDirectoryAccountId(v int64) *CreateSasTrialShrinkRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *CreateSasTrialShrinkRequest) SetTryType(v int32) *CreateSasTrialShrinkRequest {
	s.TryType = &v
	return s
}

func (s *CreateSasTrialShrinkRequest) SetTryVersion(v int32) *CreateSasTrialShrinkRequest {
	s.TryVersion = &v
	return s
}

func (s *CreateSasTrialShrinkRequest) Validate() error {
	return dara.Validate(s)
}
