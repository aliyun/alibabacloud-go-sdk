// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTokenSettings interface {
	dara.Model
	String() string
	GoString() string
	SetEnableCrossAccountAccess(v bool) *TokenSettings
	GetEnableCrossAccountAccess() *bool
	SetEnableLogDownloadJob(v bool) *TokenSettings
	GetEnableLogDownloadJob() *bool
	SetShareType(v string) *TokenSettings
	GetShareType() *string
}

type TokenSettings struct {
	// Specifies whether to allow cross-account access by using a shared link.
	EnableCrossAccountAccess *bool `json:"EnableCrossAccountAccess,omitempty" xml:"EnableCrossAccountAccess,omitempty"`
	// Specifies whether to allow downloading task logs by using a shared link.
	EnableLogDownloadJob *bool `json:"EnableLogDownloadJob,omitempty" xml:"EnableLogDownloadJob,omitempty"`
	// Specifies the purpose of the token. This parameter takes effect only when TargetType is set to tensorboard. Valid values:
	//
	// - Share: Used to share TensorBoard task information. It allows querying TensorBoard task details but does not allow access to the TensorBoard page. This is the default value.
	//
	// - Access: Used to log on to and access the TensorBoard page. The token can be used for logon within 15 minutes after it is issued, and the access validity period is 24 hours after issuance.
	//
	// example:
	//
	// Access
	ShareType *string `json:"ShareType,omitempty" xml:"ShareType,omitempty"`
}

func (s TokenSettings) String() string {
	return dara.Prettify(s)
}

func (s TokenSettings) GoString() string {
	return s.String()
}

func (s *TokenSettings) GetEnableCrossAccountAccess() *bool {
	return s.EnableCrossAccountAccess
}

func (s *TokenSettings) GetEnableLogDownloadJob() *bool {
	return s.EnableLogDownloadJob
}

func (s *TokenSettings) GetShareType() *string {
	return s.ShareType
}

func (s *TokenSettings) SetEnableCrossAccountAccess(v bool) *TokenSettings {
	s.EnableCrossAccountAccess = &v
	return s
}

func (s *TokenSettings) SetEnableLogDownloadJob(v bool) *TokenSettings {
	s.EnableLogDownloadJob = &v
	return s
}

func (s *TokenSettings) SetShareType(v string) *TokenSettings {
	s.ShareType = &v
	return s
}

func (s *TokenSettings) Validate() error {
	return dara.Validate(s)
}
