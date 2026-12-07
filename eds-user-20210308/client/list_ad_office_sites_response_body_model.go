// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAdOfficeSitesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAdOfficeSites(v []*ListAdOfficeSitesResponseBodyAdOfficeSites) *ListAdOfficeSitesResponseBody
	GetAdOfficeSites() []*ListAdOfficeSitesResponseBodyAdOfficeSites
	SetRequestId(v string) *ListAdOfficeSitesResponseBody
	GetRequestId() *string
}

type ListAdOfficeSitesResponseBody struct {
	// The list of AD workspaces for the tenant.
	AdOfficeSites []*ListAdOfficeSitesResponseBodyAdOfficeSites `json:"AdOfficeSites,omitempty" xml:"AdOfficeSites,omitempty" type:"Repeated"`
	// Id of the request
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListAdOfficeSitesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAdOfficeSitesResponseBody) GoString() string {
	return s.String()
}

func (s *ListAdOfficeSitesResponseBody) GetAdOfficeSites() []*ListAdOfficeSitesResponseBodyAdOfficeSites {
	return s.AdOfficeSites
}

func (s *ListAdOfficeSitesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAdOfficeSitesResponseBody) SetAdOfficeSites(v []*ListAdOfficeSitesResponseBodyAdOfficeSites) *ListAdOfficeSitesResponseBody {
	s.AdOfficeSites = v
	return s
}

func (s *ListAdOfficeSitesResponseBody) SetRequestId(v string) *ListAdOfficeSitesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAdOfficeSitesResponseBody) Validate() error {
	if s.AdOfficeSites != nil {
		for _, item := range s.AdOfficeSites {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAdOfficeSitesResponseBodyAdOfficeSites struct {
	// The enterprise AD domain name associated with the workspace.
	//
	// example:
	//
	// ad.example.com
	AdDomain *string `json:"AdDomain,omitempty" xml:"AdDomain,omitempty"`
	// The name of the AD workspace.
	//
	// example:
	//
	// R&D department workspace
	AdName *string `json:"AdName,omitempty" xml:"AdName,omitempty"`
	// The region ID of the AD workspace.
	//
	// example:
	//
	// cn-hangzhou
	AdRegionId *string `json:"AdRegionId,omitempty" xml:"AdRegionId,omitempty"`
	// Indicates whether the AD workspace supports advanced features.
	IsSupportAdvancedFeatures *bool `json:"IsSupportAdvancedFeatures,omitempty" xml:"IsSupportAdvancedFeatures,omitempty"`
	// The ID of the AD workspace.
	//
	// example:
	//
	// cn-hangzhou+dir-363353****
	WorkspaceName *string `json:"WorkspaceName,omitempty" xml:"WorkspaceName,omitempty"`
}

func (s ListAdOfficeSitesResponseBodyAdOfficeSites) String() string {
	return dara.Prettify(s)
}

func (s ListAdOfficeSitesResponseBodyAdOfficeSites) GoString() string {
	return s.String()
}

func (s *ListAdOfficeSitesResponseBodyAdOfficeSites) GetAdDomain() *string {
	return s.AdDomain
}

func (s *ListAdOfficeSitesResponseBodyAdOfficeSites) GetAdName() *string {
	return s.AdName
}

func (s *ListAdOfficeSitesResponseBodyAdOfficeSites) GetAdRegionId() *string {
	return s.AdRegionId
}

func (s *ListAdOfficeSitesResponseBodyAdOfficeSites) GetIsSupportAdvancedFeatures() *bool {
	return s.IsSupportAdvancedFeatures
}

func (s *ListAdOfficeSitesResponseBodyAdOfficeSites) GetWorkspaceName() *string {
	return s.WorkspaceName
}

func (s *ListAdOfficeSitesResponseBodyAdOfficeSites) SetAdDomain(v string) *ListAdOfficeSitesResponseBodyAdOfficeSites {
	s.AdDomain = &v
	return s
}

func (s *ListAdOfficeSitesResponseBodyAdOfficeSites) SetAdName(v string) *ListAdOfficeSitesResponseBodyAdOfficeSites {
	s.AdName = &v
	return s
}

func (s *ListAdOfficeSitesResponseBodyAdOfficeSites) SetAdRegionId(v string) *ListAdOfficeSitesResponseBodyAdOfficeSites {
	s.AdRegionId = &v
	return s
}

func (s *ListAdOfficeSitesResponseBodyAdOfficeSites) SetIsSupportAdvancedFeatures(v bool) *ListAdOfficeSitesResponseBodyAdOfficeSites {
	s.IsSupportAdvancedFeatures = &v
	return s
}

func (s *ListAdOfficeSitesResponseBodyAdOfficeSites) SetWorkspaceName(v string) *ListAdOfficeSitesResponseBodyAdOfficeSites {
	s.WorkspaceName = &v
	return s
}

func (s *ListAdOfficeSitesResponseBodyAdOfficeSites) Validate() error {
	return dara.Validate(s)
}
