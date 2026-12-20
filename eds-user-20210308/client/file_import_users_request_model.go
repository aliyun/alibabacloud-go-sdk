// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFileImportUsersRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAutoLockTime(v string) *FileImportUsersRequest
	GetAutoLockTime() *string
	SetBusinessChannel(v string) *FileImportUsersRequest
	GetBusinessChannel() *string
	SetFilePath(v string) *FileImportUsersRequest
	GetFilePath() *string
	SetIsLocalAdmin(v bool) *FileImportUsersRequest
	GetIsLocalAdmin() *bool
	SetOwnerType(v string) *FileImportUsersRequest
	GetOwnerType() *string
	SetPasswordExpireDays(v int32) *FileImportUsersRequest
	GetPasswordExpireDays() *int32
}

type FileImportUsersRequest struct {
	// The automatic lock time of the convenience account, in the YYYY-MM-DD HH:mm:ss format.
	//
	// example:
	//
	// 2027-12-31 18:00:00
	AutoLockTime *string `json:"AutoLockTime,omitempty" xml:"AutoLockTime,omitempty"`
	// The channel.
	//
	// example:
	//
	// ENTERPRISE
	BusinessChannel *string `json:"BusinessChannel,omitempty" xml:"BusinessChannel,omitempty"`
	// The object key of the user file to import in OSS.
	//
	// example:
	//
	// import_user_file_folder/1234567890123456/00000000-0000-4000-8000-000000000001_example-users.xlsx
	FilePath *string `json:"FilePath,omitempty" xml:"FilePath,omitempty"`
	// Specifies whether to set the imported account as the local administrator of the cloud desktop.
	IsLocalAdmin *bool `json:"IsLocalAdmin,omitempty" xml:"IsLocalAdmin,omitempty"`
	// The activation type of the convenience account to import.
	//
	// example:
	//
	// Normal
	OwnerType *string `json:"OwnerType,omitempty" xml:"OwnerType,omitempty"`
	// The password validity period of the imported account, in days.
	//
	// example:
	//
	// 30
	PasswordExpireDays *int32 `json:"PasswordExpireDays,omitempty" xml:"PasswordExpireDays,omitempty"`
}

func (s FileImportUsersRequest) String() string {
	return dara.Prettify(s)
}

func (s FileImportUsersRequest) GoString() string {
	return s.String()
}

func (s *FileImportUsersRequest) GetAutoLockTime() *string {
	return s.AutoLockTime
}

func (s *FileImportUsersRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *FileImportUsersRequest) GetFilePath() *string {
	return s.FilePath
}

func (s *FileImportUsersRequest) GetIsLocalAdmin() *bool {
	return s.IsLocalAdmin
}

func (s *FileImportUsersRequest) GetOwnerType() *string {
	return s.OwnerType
}

func (s *FileImportUsersRequest) GetPasswordExpireDays() *int32 {
	return s.PasswordExpireDays
}

func (s *FileImportUsersRequest) SetAutoLockTime(v string) *FileImportUsersRequest {
	s.AutoLockTime = &v
	return s
}

func (s *FileImportUsersRequest) SetBusinessChannel(v string) *FileImportUsersRequest {
	s.BusinessChannel = &v
	return s
}

func (s *FileImportUsersRequest) SetFilePath(v string) *FileImportUsersRequest {
	s.FilePath = &v
	return s
}

func (s *FileImportUsersRequest) SetIsLocalAdmin(v bool) *FileImportUsersRequest {
	s.IsLocalAdmin = &v
	return s
}

func (s *FileImportUsersRequest) SetOwnerType(v string) *FileImportUsersRequest {
	s.OwnerType = &v
	return s
}

func (s *FileImportUsersRequest) SetPasswordExpireDays(v int32) *FileImportUsersRequest {
	s.PasswordExpireDays = &v
	return s
}

func (s *FileImportUsersRequest) Validate() error {
	return dara.Validate(s)
}
