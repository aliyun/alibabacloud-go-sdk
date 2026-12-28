// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRefreshContainerAssetsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAssetType(v string) *RefreshContainerAssetsRequest
	GetAssetType() *string
	SetResourceDirectoryAccountId(v int64) *RefreshContainerAssetsRequest
	GetResourceDirectoryAccountId() *int64
}

type RefreshContainerAssetsRequest struct {
	// Specifies the Asset Type of the container to refresh. Valid values:
	//
	// - **IMAGE**: container image.
	//
	// - **CONTAINER**: container.
	//
	// This parameter is required.
	//
	// example:
	//
	// IMAGE
	AssetType *string `json:"AssetType,omitempty" xml:"AssetType,omitempty"`
	// The ID of the member accounts (Alibaba Cloud account) in the resource directory folder.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s RefreshContainerAssetsRequest) String() string {
	return dara.Prettify(s)
}

func (s RefreshContainerAssetsRequest) GoString() string {
	return s.String()
}

func (s *RefreshContainerAssetsRequest) GetAssetType() *string {
	return s.AssetType
}

func (s *RefreshContainerAssetsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *RefreshContainerAssetsRequest) SetAssetType(v string) *RefreshContainerAssetsRequest {
	s.AssetType = &v
	return s
}

func (s *RefreshContainerAssetsRequest) SetResourceDirectoryAccountId(v int64) *RefreshContainerAssetsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *RefreshContainerAssetsRequest) Validate() error {
	return dara.Validate(s)
}
