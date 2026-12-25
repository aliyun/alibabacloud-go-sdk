// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSasTrialRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CreateSasTrialRequest
	GetClientToken() *string
	SetDryRun(v bool) *CreateSasTrialRequest
	GetDryRun() *bool
	SetFromEcs(v bool) *CreateSasTrialRequest
	GetFromEcs() *bool
	SetLang(v string) *CreateSasTrialRequest
	GetLang() *string
	SetRequestForm(v *CreateSasTrialRequestRequestForm) *CreateSasTrialRequest
	GetRequestForm() *CreateSasTrialRequestRequestForm
	SetResourceDirectoryAccountId(v int64) *CreateSasTrialRequest
	GetResourceDirectoryAccountId() *int64
	SetTryType(v int32) *CreateSasTrialRequest
	GetTryType() *int32
	SetTryVersion(v int32) *CreateSasTrialRequest
	GetTryVersion() *int32
}

type CreateSasTrialRequest struct {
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
	RequestForm *CreateSasTrialRequestRequestForm `json:"RequestForm,omitempty" xml:"RequestForm,omitempty" type:"Struct"`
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

func (s CreateSasTrialRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateSasTrialRequest) GoString() string {
	return s.String()
}

func (s *CreateSasTrialRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateSasTrialRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *CreateSasTrialRequest) GetFromEcs() *bool {
	return s.FromEcs
}

func (s *CreateSasTrialRequest) GetLang() *string {
	return s.Lang
}

func (s *CreateSasTrialRequest) GetRequestForm() *CreateSasTrialRequestRequestForm {
	return s.RequestForm
}

func (s *CreateSasTrialRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *CreateSasTrialRequest) GetTryType() *int32 {
	return s.TryType
}

func (s *CreateSasTrialRequest) GetTryVersion() *int32 {
	return s.TryVersion
}

func (s *CreateSasTrialRequest) SetClientToken(v string) *CreateSasTrialRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateSasTrialRequest) SetDryRun(v bool) *CreateSasTrialRequest {
	s.DryRun = &v
	return s
}

func (s *CreateSasTrialRequest) SetFromEcs(v bool) *CreateSasTrialRequest {
	s.FromEcs = &v
	return s
}

func (s *CreateSasTrialRequest) SetLang(v string) *CreateSasTrialRequest {
	s.Lang = &v
	return s
}

func (s *CreateSasTrialRequest) SetRequestForm(v *CreateSasTrialRequestRequestForm) *CreateSasTrialRequest {
	s.RequestForm = v
	return s
}

func (s *CreateSasTrialRequest) SetResourceDirectoryAccountId(v int64) *CreateSasTrialRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *CreateSasTrialRequest) SetTryType(v int32) *CreateSasTrialRequest {
	s.TryType = &v
	return s
}

func (s *CreateSasTrialRequest) SetTryVersion(v int32) *CreateSasTrialRequest {
	s.TryVersion = &v
	return s
}

func (s *CreateSasTrialRequest) Validate() error {
	if s.RequestForm != nil {
		if err := s.RequestForm.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateSasTrialRequestRequestForm struct {
	// The reason for applying for the trial.
	//
	// example:
	//
	// for poc
	TryReason *string `json:"TryReason,omitempty" xml:"TryReason,omitempty"`
}

func (s CreateSasTrialRequestRequestForm) String() string {
	return dara.Prettify(s)
}

func (s CreateSasTrialRequestRequestForm) GoString() string {
	return s.String()
}

func (s *CreateSasTrialRequestRequestForm) GetTryReason() *string {
	return s.TryReason
}

func (s *CreateSasTrialRequestRequestForm) SetTryReason(v string) *CreateSasTrialRequestRequestForm {
	s.TryReason = &v
	return s
}

func (s *CreateSasTrialRequestRequestForm) Validate() error {
	return dara.Validate(s)
}
