// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeOrgsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetNextToken(v string) *DescribeOrgsResponseBody
	GetNextToken() *string
	SetOrgs(v []*DescribeOrgsResponseBodyOrgs) *DescribeOrgsResponseBody
	GetOrgs() []*DescribeOrgsResponseBodyOrgs
	SetRequestId(v string) *DescribeOrgsResponseBody
	GetRequestId() *string
}

type DescribeOrgsResponseBody struct {
	// The pagination token. Set the value to the NextToken parameter returned by the previous API call.
	//
	// example:
	//
	// AAAAAV3MpHK****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The list of organizations.
	Orgs []*DescribeOrgsResponseBodyOrgs `json:"Orgs,omitempty" xml:"Orgs,omitempty" type:"Repeated"`
	// The request ID.
	//
	// example:
	//
	// 0B4BB****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeOrgsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeOrgsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeOrgsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeOrgsResponseBody) GetOrgs() []*DescribeOrgsResponseBodyOrgs {
	return s.Orgs
}

func (s *DescribeOrgsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeOrgsResponseBody) SetNextToken(v string) *DescribeOrgsResponseBody {
	s.NextToken = &v
	return s
}

func (s *DescribeOrgsResponseBody) SetOrgs(v []*DescribeOrgsResponseBodyOrgs) *DescribeOrgsResponseBody {
	s.Orgs = v
	return s
}

func (s *DescribeOrgsResponseBody) SetRequestId(v string) *DescribeOrgsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeOrgsResponseBody) Validate() error {
	if s.Orgs != nil {
		for _, item := range s.Orgs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeOrgsResponseBodyOrgs struct {
	// The access type of the organization node. A value of MANAGEABLE indicates a manageable node. A value of PATH_ONLY indicates that the node is used only to display the full path to the root organization.
	//
	// example:
	//
	// MANAGEABLE
	AccessType *string `json:"AccessType,omitempty" xml:"AccessType,omitempty"`
	// The organization ID.
	//
	// example:
	//
	// org-1mox****
	OrgId *string `json:"OrgId,omitempty" xml:"OrgId,omitempty"`
	// The name of the organization.
	//
	// example:
	//
	// Design Department****
	OrgName *string `json:"OrgName,omitempty" xml:"OrgName,omitempty"`
	// The name path from the root organization to the current organization.
	//
	// example:
	//
	// Product Department/Design Department
	OrgNamePath *string `json:"OrgNamePath,omitempty" xml:"OrgNamePath,omitempty"`
	// The ID of the parent organization.
	//
	// example:
	//
	// org-ezqr****
	ParentOrgId *string `json:"ParentOrgId,omitempty" xml:"ParentOrgId,omitempty"`
	// The list of resource policies associated with the organization.
	ResourcePolicyList []*DescribeOrgsResponseBodyOrgsResourcePolicyList `json:"ResourcePolicyList,omitempty" xml:"ResourcePolicyList,omitempty" type:"Repeated"`
}

func (s DescribeOrgsResponseBodyOrgs) String() string {
	return dara.Prettify(s)
}

func (s DescribeOrgsResponseBodyOrgs) GoString() string {
	return s.String()
}

func (s *DescribeOrgsResponseBodyOrgs) GetAccessType() *string {
	return s.AccessType
}

func (s *DescribeOrgsResponseBodyOrgs) GetOrgId() *string {
	return s.OrgId
}

func (s *DescribeOrgsResponseBodyOrgs) GetOrgName() *string {
	return s.OrgName
}

func (s *DescribeOrgsResponseBodyOrgs) GetOrgNamePath() *string {
	return s.OrgNamePath
}

func (s *DescribeOrgsResponseBodyOrgs) GetParentOrgId() *string {
	return s.ParentOrgId
}

func (s *DescribeOrgsResponseBodyOrgs) GetResourcePolicyList() []*DescribeOrgsResponseBodyOrgsResourcePolicyList {
	return s.ResourcePolicyList
}

func (s *DescribeOrgsResponseBodyOrgs) SetAccessType(v string) *DescribeOrgsResponseBodyOrgs {
	s.AccessType = &v
	return s
}

func (s *DescribeOrgsResponseBodyOrgs) SetOrgId(v string) *DescribeOrgsResponseBodyOrgs {
	s.OrgId = &v
	return s
}

func (s *DescribeOrgsResponseBodyOrgs) SetOrgName(v string) *DescribeOrgsResponseBodyOrgs {
	s.OrgName = &v
	return s
}

func (s *DescribeOrgsResponseBodyOrgs) SetOrgNamePath(v string) *DescribeOrgsResponseBodyOrgs {
	s.OrgNamePath = &v
	return s
}

func (s *DescribeOrgsResponseBodyOrgs) SetParentOrgId(v string) *DescribeOrgsResponseBodyOrgs {
	s.ParentOrgId = &v
	return s
}

func (s *DescribeOrgsResponseBodyOrgs) SetResourcePolicyList(v []*DescribeOrgsResponseBodyOrgsResourcePolicyList) *DescribeOrgsResponseBodyOrgs {
	s.ResourcePolicyList = v
	return s
}

func (s *DescribeOrgsResponseBodyOrgs) Validate() error {
	if s.ResourcePolicyList != nil {
		for _, item := range s.ResourcePolicyList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeOrgsResponseBodyOrgsResourcePolicyList struct {
	// The resource policy ID.
	//
	// example:
	//
	// policy-example
	PolicyId *string `json:"PolicyId,omitempty" xml:"PolicyId,omitempty"`
	// The Policy Name.
	//
	// example:
	//
	// 示例资源策略
	PolicyName *string `json:"PolicyName,omitempty" xml:"PolicyName,omitempty"`
}

func (s DescribeOrgsResponseBodyOrgsResourcePolicyList) String() string {
	return dara.Prettify(s)
}

func (s DescribeOrgsResponseBodyOrgsResourcePolicyList) GoString() string {
	return s.String()
}

func (s *DescribeOrgsResponseBodyOrgsResourcePolicyList) GetPolicyId() *string {
	return s.PolicyId
}

func (s *DescribeOrgsResponseBodyOrgsResourcePolicyList) GetPolicyName() *string {
	return s.PolicyName
}

func (s *DescribeOrgsResponseBodyOrgsResourcePolicyList) SetPolicyId(v string) *DescribeOrgsResponseBodyOrgsResourcePolicyList {
	s.PolicyId = &v
	return s
}

func (s *DescribeOrgsResponseBodyOrgsResourcePolicyList) SetPolicyName(v string) *DescribeOrgsResponseBodyOrgsResourcePolicyList {
	s.PolicyName = &v
	return s
}

func (s *DescribeOrgsResponseBodyOrgsResourcePolicyList) Validate() error {
	return dara.Validate(s)
}
