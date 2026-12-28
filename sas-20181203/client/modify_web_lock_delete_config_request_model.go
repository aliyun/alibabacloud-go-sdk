// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyWebLockDeleteConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v int32) *ModifyWebLockDeleteConfigRequest
	GetId() *int32
	SetLang(v string) *ModifyWebLockDeleteConfigRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *ModifyWebLockDeleteConfigRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *ModifyWebLockDeleteConfigRequest
	GetSourceIp() *string
	SetUuid(v string) *ModifyWebLockDeleteConfigRequest
	GetUuid() *string
}

type ModifyWebLockDeleteConfigRequest struct {
	// The ID of the protected directory to be deleted.
	//
	// > You can call the [DescribeWebLockConfigList](~~DescribeWebLockConfigList~~) operation to obtain the ID of the protected directory.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12
	Id *int32 `json:"Id,omitempty" xml:"Id,omitempty"`
	// Specifies the language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the member accounts in the resource directory (folder). The member accounts are Alibaba Cloud accounts.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The IP address of the access source.
	//
	// example:
	//
	// 1.2.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
	// The UUID of the server from which you want to delete the protected directory.
	//
	// > You can call the [DescribeWebLockConfigList](~~DescribeWebLockConfigList~~) operation to obtain the UUID of the server.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7f7fe9a2-55de-4b9d-a37a-0d981d36****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
}

func (s ModifyWebLockDeleteConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyWebLockDeleteConfigRequest) GoString() string {
	return s.String()
}

func (s *ModifyWebLockDeleteConfigRequest) GetId() *int32 {
	return s.Id
}

func (s *ModifyWebLockDeleteConfigRequest) GetLang() *string {
	return s.Lang
}

func (s *ModifyWebLockDeleteConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ModifyWebLockDeleteConfigRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *ModifyWebLockDeleteConfigRequest) GetUuid() *string {
	return s.Uuid
}

func (s *ModifyWebLockDeleteConfigRequest) SetId(v int32) *ModifyWebLockDeleteConfigRequest {
	s.Id = &v
	return s
}

func (s *ModifyWebLockDeleteConfigRequest) SetLang(v string) *ModifyWebLockDeleteConfigRequest {
	s.Lang = &v
	return s
}

func (s *ModifyWebLockDeleteConfigRequest) SetResourceDirectoryAccountId(v int64) *ModifyWebLockDeleteConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ModifyWebLockDeleteConfigRequest) SetSourceIp(v string) *ModifyWebLockDeleteConfigRequest {
	s.SourceIp = &v
	return s
}

func (s *ModifyWebLockDeleteConfigRequest) SetUuid(v string) *ModifyWebLockDeleteConfigRequest {
	s.Uuid = &v
	return s
}

func (s *ModifyWebLockDeleteConfigRequest) Validate() error {
	return dara.Validate(s)
}
