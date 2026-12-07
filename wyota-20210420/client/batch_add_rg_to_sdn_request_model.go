// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchAddRgToSdnRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOfficeSiteId(v string) *BatchAddRgToSdnRequest
	GetOfficeSiteId() *string
	SetOfficeSiteRegion(v string) *BatchAddRgToSdnRequest
	GetOfficeSiteRegion() *string
	SetResourceGroupIdJsonList(v string) *BatchAddRgToSdnRequest
	GetResourceGroupIdJsonList() *string
	SetResourceGroupNameJsonList(v string) *BatchAddRgToSdnRequest
	GetResourceGroupNameJsonList() *string
}

type BatchAddRgToSdnRequest struct {
	// The workspace ID.
	//
	// example:
	//
	// cn-hangzhou+dir-363353****
	OfficeSiteId *string `json:"OfficeSiteId,omitempty" xml:"OfficeSiteId,omitempty"`
	// The region of the workspace.
	//
	// example:
	//
	// cn-hangzhou
	OfficeSiteRegion *string `json:"OfficeSiteRegion,omitempty" xml:"OfficeSiteRegion,omitempty"`
	// The list of resource group IDs.
	//
	// example:
	//
	// ["rg-cyo0il2pzge1***"]
	ResourceGroupIdJsonList *string `json:"ResourceGroupIdJsonList,omitempty" xml:"ResourceGroupIdJsonList,omitempty"`
	// The list of resource group names.
	//
	// example:
	//
	// ["Test resource group"]
	ResourceGroupNameJsonList *string `json:"ResourceGroupNameJsonList,omitempty" xml:"ResourceGroupNameJsonList,omitempty"`
}

func (s BatchAddRgToSdnRequest) String() string {
	return dara.Prettify(s)
}

func (s BatchAddRgToSdnRequest) GoString() string {
	return s.String()
}

func (s *BatchAddRgToSdnRequest) GetOfficeSiteId() *string {
	return s.OfficeSiteId
}

func (s *BatchAddRgToSdnRequest) GetOfficeSiteRegion() *string {
	return s.OfficeSiteRegion
}

func (s *BatchAddRgToSdnRequest) GetResourceGroupIdJsonList() *string {
	return s.ResourceGroupIdJsonList
}

func (s *BatchAddRgToSdnRequest) GetResourceGroupNameJsonList() *string {
	return s.ResourceGroupNameJsonList
}

func (s *BatchAddRgToSdnRequest) SetOfficeSiteId(v string) *BatchAddRgToSdnRequest {
	s.OfficeSiteId = &v
	return s
}

func (s *BatchAddRgToSdnRequest) SetOfficeSiteRegion(v string) *BatchAddRgToSdnRequest {
	s.OfficeSiteRegion = &v
	return s
}

func (s *BatchAddRgToSdnRequest) SetResourceGroupIdJsonList(v string) *BatchAddRgToSdnRequest {
	s.ResourceGroupIdJsonList = &v
	return s
}

func (s *BatchAddRgToSdnRequest) SetResourceGroupNameJsonList(v string) *BatchAddRgToSdnRequest {
	s.ResourceGroupNameJsonList = &v
	return s
}

func (s *BatchAddRgToSdnRequest) Validate() error {
	return dara.Validate(s)
}
