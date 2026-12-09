// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyOperateVulRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *ModifyOperateVulRequest
	GetClientToken() *string
	SetDryRun(v bool) *ModifyOperateVulRequest
	GetDryRun() *bool
	SetFrom(v string) *ModifyOperateVulRequest
	GetFrom() *string
	SetInfo(v string) *ModifyOperateVulRequest
	GetInfo() *string
	SetOperateType(v string) *ModifyOperateVulRequest
	GetOperateType() *string
	SetReason(v string) *ModifyOperateVulRequest
	GetReason() *string
	SetResourceDirectoryAccountId(v int64) *ModifyOperateVulRequest
	GetResourceDirectoryAccountId() *int64
	SetType(v string) *ModifyOperateVulRequest
	GetType() *string
}

type ModifyOperateVulRequest struct {
	// The client token that is used to ensure the idempotence of the request. You must use different tokens for different requests. The token can contain only ASCII characters and cannot exceed 64 characters in length.
	//
	// example:
	//
	// 02fb3da4-130e-11e9-8e44-0016e04115b
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to only precheck the request. Valid values: **true**: only prechecks the request and does not perform the actual operation; **false**: performs the actual operation.
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The source identifier of the request. Set the value to **sas**.
	//
	// example:
	//
	// sas
	From *string `json:"From,omitempty" xml:"From,omitempty"`
	// The information about the vulnerabilities to be processed. This parameter is in JSON format and contains the following fields:
	//
	// - **name**: The name of the vulnerability.
	//
	// - **uuid**: The UUID of the server where the vulnerability exists.
	//
	// - **tag**: The tag of the vulnerability. Valid values:
	//
	//     - **oval**: Linux software vulnerability.
	//
	//     - **system**: Windows system vulnerability.
	//
	//     - **cms**: Web-CMS vulnerability.
	//
	// > For other vulnerability types, you can call the [DescribeVulList](~~DescribeVulList~~) operation to obtain the vulnerability information.
	//
	// - **isFront**: Specifies whether the Windows patch is a prerequisite patch. This parameter is required only when you process Windows system vulnerabilities. You can ignore this parameter when you process other types of vulnerabilities. Valid values:
	//
	//     - **0**: No.
	//
	//     - **1**: Yes.
	//
	// > You can process multiple vulnerabilities at a time. Separate multiple pieces of vulnerability information with commas (,). You can call the [DescribeVulList](~~DescribeVulList~~) operation to obtain the vulnerability information.
	//
	// This parameter is required.
	//
	// example:
	//
	// [{"name":"alilinux2:2.1903:ALINUX2-SA-2022:0007","uuid":"a3bb82a8-a3bd-4546-acce-45ac34af****","tag":"oval","isFront":0},{"name":"alilinux2:2.1903:ALINUX2-SA-2022:0007","uuid":"98a6fecc-88cd-46f2-8e35-f808a388****","tag":"oval","isFront":0}]
	Info *string `json:"Info,omitempty" xml:"Info,omitempty"`
	// The operation to perform on the vulnerability. Valid values:
	//
	// - **vul_fix**: Fixes the vulnerability.
	//
	// - **vul_verify**: Verifies the vulnerability.
	//
	// - **vul_ignore**: Ignores the vulnerability.
	//
	// - **vul_undo_ignore**: Cancels ignoring the vulnerability.
	//
	// - **vul_delete**: Deletes the vulnerability.
	//
	// This parameter is required.
	//
	// example:
	//
	// vul_fix
	OperateType *string `json:"OperateType,omitempty" xml:"OperateType,omitempty"`
	// The reason for ignoring the vulnerability.
	//
	// > This parameter is required only when the operation to perform on the vulnerability is **ignore*	- (that is, **OperateType*	- is set to **vul_ignore**).
	//
	// example:
	//
	// not operate
	Reason *string `json:"Reason,omitempty" xml:"Reason,omitempty"`
	// The ID of the primary account of the member accounts in the resource folder.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 1234567890123456
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The type of the vulnerability to be processed. Valid values:
	//
	// - **cve**: Linux software vulnerability.
	//
	// - **sys**: Windows system vulnerability.
	//
	// - **cms**: Web-CMS vulnerability.
	//
	// - **emg**: Emergency vulnerability.
	//
	// - **app**: Application vulnerability.
	//
	// - **sca**: Software composition analysis vulnerability.
	//
	// > You cannot execute vulnerability fix operations for emergency vulnerabilities, application vulnerabilities, or software composition analysis vulnerabilities.
	//
	// This parameter is required.
	//
	// example:
	//
	// cve
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ModifyOperateVulRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyOperateVulRequest) GoString() string {
	return s.String()
}

func (s *ModifyOperateVulRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *ModifyOperateVulRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *ModifyOperateVulRequest) GetFrom() *string {
	return s.From
}

func (s *ModifyOperateVulRequest) GetInfo() *string {
	return s.Info
}

func (s *ModifyOperateVulRequest) GetOperateType() *string {
	return s.OperateType
}

func (s *ModifyOperateVulRequest) GetReason() *string {
	return s.Reason
}

func (s *ModifyOperateVulRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ModifyOperateVulRequest) GetType() *string {
	return s.Type
}

func (s *ModifyOperateVulRequest) SetClientToken(v string) *ModifyOperateVulRequest {
	s.ClientToken = &v
	return s
}

func (s *ModifyOperateVulRequest) SetDryRun(v bool) *ModifyOperateVulRequest {
	s.DryRun = &v
	return s
}

func (s *ModifyOperateVulRequest) SetFrom(v string) *ModifyOperateVulRequest {
	s.From = &v
	return s
}

func (s *ModifyOperateVulRequest) SetInfo(v string) *ModifyOperateVulRequest {
	s.Info = &v
	return s
}

func (s *ModifyOperateVulRequest) SetOperateType(v string) *ModifyOperateVulRequest {
	s.OperateType = &v
	return s
}

func (s *ModifyOperateVulRequest) SetReason(v string) *ModifyOperateVulRequest {
	s.Reason = &v
	return s
}

func (s *ModifyOperateVulRequest) SetResourceDirectoryAccountId(v int64) *ModifyOperateVulRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ModifyOperateVulRequest) SetType(v string) *ModifyOperateVulRequest {
	s.Type = &v
	return s
}

func (s *ModifyOperateVulRequest) Validate() error {
	return dara.Validate(s)
}
