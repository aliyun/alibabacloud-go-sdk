// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeUnusualDesktopUserResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetNextToken(v string) *DescribeUnusualDesktopUserResponseBody
	GetNextToken() *string
	SetRequestId(v string) *DescribeUnusualDesktopUserResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *DescribeUnusualDesktopUserResponseBody
	GetTotalCount() *int32
	SetUnusualDesktopUsers(v []*DescribeUnusualDesktopUserResponseBodyUnusualDesktopUsers) *DescribeUnusualDesktopUserResponseBody
	GetUnusualDesktopUsers() []*DescribeUnusualDesktopUserResponseBodyUnusualDesktopUsers
}

type DescribeUnusualDesktopUserResponseBody struct {
	// The token used to start the next query. If this parameter is empty, no more results are available.
	//
	// example:
	//
	// caeba0bbb2be03f84eb48b699f0a****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of query results.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
	// The list of resources associated with unavailable AD domain accounts, including the resource ID, name, workspace information, and the names of the unavailable AD domain accounts.
	UnusualDesktopUsers []*DescribeUnusualDesktopUserResponseBodyUnusualDesktopUsers `json:"UnusualDesktopUsers,omitempty" xml:"UnusualDesktopUsers,omitempty" type:"Repeated"`
}

func (s DescribeUnusualDesktopUserResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeUnusualDesktopUserResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeUnusualDesktopUserResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeUnusualDesktopUserResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeUnusualDesktopUserResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeUnusualDesktopUserResponseBody) GetUnusualDesktopUsers() []*DescribeUnusualDesktopUserResponseBodyUnusualDesktopUsers {
	return s.UnusualDesktopUsers
}

func (s *DescribeUnusualDesktopUserResponseBody) SetNextToken(v string) *DescribeUnusualDesktopUserResponseBody {
	s.NextToken = &v
	return s
}

func (s *DescribeUnusualDesktopUserResponseBody) SetRequestId(v string) *DescribeUnusualDesktopUserResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeUnusualDesktopUserResponseBody) SetTotalCount(v int32) *DescribeUnusualDesktopUserResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeUnusualDesktopUserResponseBody) SetUnusualDesktopUsers(v []*DescribeUnusualDesktopUserResponseBodyUnusualDesktopUsers) *DescribeUnusualDesktopUserResponseBody {
	s.UnusualDesktopUsers = v
	return s
}

func (s *DescribeUnusualDesktopUserResponseBody) Validate() error {
	if s.UnusualDesktopUsers != nil {
		for _, item := range s.UnusualDesktopUsers {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeUnusualDesktopUserResponseBodyUnusualDesktopUsers struct {
	// The workspace ID.
	//
	// example:
	//
	// cn-shanghai+dir-48*
	OfficeSiteId *string `json:"OfficeSiteId,omitempty" xml:"OfficeSiteId,omitempty"`
	// The workspace name.
	//
	// example:
	//
	// WUYING Workspace 01
	OfficeSiteName *string `json:"OfficeSiteName,omitempty" xml:"OfficeSiteName,omitempty"`
	// The resource ID, which is the cloud desktop ID or cloud desktop pool ID.
	//
	// example:
	//
	// ecd-65zx70kkumz38p3v*
	ResourceId *string `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
	// The resource name, which is the cloud desktop name or cloud desktop pool name.
	//
	// example:
	//
	// user01\"s desktop
	ResourceName *string `json:"ResourceName,omitempty" xml:"ResourceName,omitempty"`
	// The resource type. A value of desktop indicates a cloud desktop, and a value of desktopGroup indicates a cloud desktop pool.
	//
	// example:
	//
	// desktop
	ResourceType *string `json:"ResourceType,omitempty" xml:"ResourceType,omitempty"`
	// The name of the unavailable AD domain account.
	//
	// example:
	//
	// user01
	UnusualUser *string `json:"UnusualUser,omitempty" xml:"UnusualUser,omitempty"`
}

func (s DescribeUnusualDesktopUserResponseBodyUnusualDesktopUsers) String() string {
	return dara.Prettify(s)
}

func (s DescribeUnusualDesktopUserResponseBodyUnusualDesktopUsers) GoString() string {
	return s.String()
}

func (s *DescribeUnusualDesktopUserResponseBodyUnusualDesktopUsers) GetOfficeSiteId() *string {
	return s.OfficeSiteId
}

func (s *DescribeUnusualDesktopUserResponseBodyUnusualDesktopUsers) GetOfficeSiteName() *string {
	return s.OfficeSiteName
}

func (s *DescribeUnusualDesktopUserResponseBodyUnusualDesktopUsers) GetResourceId() *string {
	return s.ResourceId
}

func (s *DescribeUnusualDesktopUserResponseBodyUnusualDesktopUsers) GetResourceName() *string {
	return s.ResourceName
}

func (s *DescribeUnusualDesktopUserResponseBodyUnusualDesktopUsers) GetResourceType() *string {
	return s.ResourceType
}

func (s *DescribeUnusualDesktopUserResponseBodyUnusualDesktopUsers) GetUnusualUser() *string {
	return s.UnusualUser
}

func (s *DescribeUnusualDesktopUserResponseBodyUnusualDesktopUsers) SetOfficeSiteId(v string) *DescribeUnusualDesktopUserResponseBodyUnusualDesktopUsers {
	s.OfficeSiteId = &v
	return s
}

func (s *DescribeUnusualDesktopUserResponseBodyUnusualDesktopUsers) SetOfficeSiteName(v string) *DescribeUnusualDesktopUserResponseBodyUnusualDesktopUsers {
	s.OfficeSiteName = &v
	return s
}

func (s *DescribeUnusualDesktopUserResponseBodyUnusualDesktopUsers) SetResourceId(v string) *DescribeUnusualDesktopUserResponseBodyUnusualDesktopUsers {
	s.ResourceId = &v
	return s
}

func (s *DescribeUnusualDesktopUserResponseBodyUnusualDesktopUsers) SetResourceName(v string) *DescribeUnusualDesktopUserResponseBodyUnusualDesktopUsers {
	s.ResourceName = &v
	return s
}

func (s *DescribeUnusualDesktopUserResponseBodyUnusualDesktopUsers) SetResourceType(v string) *DescribeUnusualDesktopUserResponseBodyUnusualDesktopUsers {
	s.ResourceType = &v
	return s
}

func (s *DescribeUnusualDesktopUserResponseBodyUnusualDesktopUsers) SetUnusualUser(v string) *DescribeUnusualDesktopUserResponseBodyUnusualDesktopUsers {
	s.UnusualUser = &v
	return s
}

func (s *DescribeUnusualDesktopUserResponseBodyUnusualDesktopUsers) Validate() error {
	return dara.Validate(s)
}
