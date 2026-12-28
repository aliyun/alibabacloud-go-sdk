// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpgradeVersionByUuidsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *UpgradeVersionByUuidsRequest
	GetResourceDirectoryAccountId() *int64
	SetUpgradeVersion(v string) *UpgradeVersionByUuidsRequest
	GetUpgradeVersion() *string
	SetUuidList(v []*string) *UpgradeVersionByUuidsRequest
	GetUuidList() []*string
}

type UpgradeVersionByUuidsRequest struct {
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// Specifies the target version for the upgrade.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0.0.9
	UpgradeVersion *string `json:"UpgradeVersion,omitempty" xml:"UpgradeVersion,omitempty"`
	// Specifies the list of UUIDs of the assets to be checked.
	//
	// This parameter is required.
	UuidList []*string `json:"UuidList,omitempty" xml:"UuidList,omitempty" type:"Repeated"`
}

func (s UpgradeVersionByUuidsRequest) String() string {
	return dara.Prettify(s)
}

func (s UpgradeVersionByUuidsRequest) GoString() string {
	return s.String()
}

func (s *UpgradeVersionByUuidsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *UpgradeVersionByUuidsRequest) GetUpgradeVersion() *string {
	return s.UpgradeVersion
}

func (s *UpgradeVersionByUuidsRequest) GetUuidList() []*string {
	return s.UuidList
}

func (s *UpgradeVersionByUuidsRequest) SetResourceDirectoryAccountId(v int64) *UpgradeVersionByUuidsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *UpgradeVersionByUuidsRequest) SetUpgradeVersion(v string) *UpgradeVersionByUuidsRequest {
	s.UpgradeVersion = &v
	return s
}

func (s *UpgradeVersionByUuidsRequest) SetUuidList(v []*string) *UpgradeVersionByUuidsRequest {
	s.UuidList = v
	return s
}

func (s *UpgradeVersionByUuidsRequest) Validate() error {
	return dara.Validate(s)
}
