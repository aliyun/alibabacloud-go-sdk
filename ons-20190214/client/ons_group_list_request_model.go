// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOnsGroupListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGroupId(v string) *OnsGroupListRequest
	GetGroupId() *string
	SetGroupType(v string) *OnsGroupListRequest
	GetGroupType() *string
	SetInstanceId(v string) *OnsGroupListRequest
	GetInstanceId() *string
	SetMaxResults(v int32) *OnsGroupListRequest
	GetMaxResults() *int32
	SetNextToken(v string) *OnsGroupListRequest
	GetNextToken() *string
	SetTag(v []*OnsGroupListRequestTag) *OnsGroupListRequest
	GetTag() []*OnsGroupListRequestTag
}

type OnsGroupListRequest struct {
	// The group ID used for fuzzy match. If you do not specify this parameter, all group IDs are queried.
	//
	// If you enter GID_ABC, a fuzzy match is performed by using prefix and suffix matching. All group IDs that contain \*GID_ABC\	- are returned, such as GID_test_GID_ABC_123 and GID_ABC_356.
	//
	// example:
	//
	// GID_test_group_id
	GroupId *string `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
	// The protocol applicable to the queried group IDs. Group IDs for the TCP protocol and the HTTP protocol cannot be shared and must be created separately. Valid values:
	//
	// - **tcp**: the default value. This value indicates that the group ID is applicable only to message sending and receiving over the TCP protocol.
	//
	// - **http**: This value indicates that the group ID is applicable only to message sending and receiving over the HTTP protocol.
	//
	// example:
	//
	// tcp
	GroupType *string `json:"GroupType,omitempty" xml:"GroupType,omitempty"`
	// The instance ID corresponding to the group ID for which you want to retrieve the resources.
	//
	// example:
	//
	// MQ_INST_111111111111_DOxxxxxx
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The maximum number of entries per page. Valid values: 1 to 1000. If you do not specify this parameter, pagination is not applied and all data is returned for compatibility with earlier API versions. If you specify this parameter, pagination is applied.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The NextToken returned from the previous call. Do not specify this parameter for the first query. You must specify this parameter together with MaxResults. If you specify only this parameter, a parameter error is reported.
	//
	// example:
	//
	// FFmyTO70tTpLG6I3FmYAXG****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The list of tags bound to the group IDs. The list can contain up to 20 elements.
	Tag []*OnsGroupListRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
}

func (s OnsGroupListRequest) String() string {
	return dara.Prettify(s)
}

func (s OnsGroupListRequest) GoString() string {
	return s.String()
}

func (s *OnsGroupListRequest) GetGroupId() *string {
	return s.GroupId
}

func (s *OnsGroupListRequest) GetGroupType() *string {
	return s.GroupType
}

func (s *OnsGroupListRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *OnsGroupListRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *OnsGroupListRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *OnsGroupListRequest) GetTag() []*OnsGroupListRequestTag {
	return s.Tag
}

func (s *OnsGroupListRequest) SetGroupId(v string) *OnsGroupListRequest {
	s.GroupId = &v
	return s
}

func (s *OnsGroupListRequest) SetGroupType(v string) *OnsGroupListRequest {
	s.GroupType = &v
	return s
}

func (s *OnsGroupListRequest) SetInstanceId(v string) *OnsGroupListRequest {
	s.InstanceId = &v
	return s
}

func (s *OnsGroupListRequest) SetMaxResults(v int32) *OnsGroupListRequest {
	s.MaxResults = &v
	return s
}

func (s *OnsGroupListRequest) SetNextToken(v string) *OnsGroupListRequest {
	s.NextToken = &v
	return s
}

func (s *OnsGroupListRequest) SetTag(v []*OnsGroupListRequestTag) *OnsGroupListRequest {
	s.Tag = v
	return s
}

func (s *OnsGroupListRequest) Validate() error {
	if s.Tag != nil {
		for _, item := range s.Tag {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type OnsGroupListRequestTag struct {
	// The tag key of the group ID. You must specify both **Key*	- and **Value*	- or leave both empty. If you specify both, the system filters group IDs based on the tag. If you leave both empty, all group IDs are queried.
	//
	// - If you specify this parameter, the value cannot be an empty string.
	//
	// - The value can be up to 128 characters in length. It cannot start with `aliyun` or `acs:`, and cannot contain `http://` or `https://`.
	//
	// This parameter is required.
	//
	// example:
	//
	// CartService
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value of the group ID. You must specify both **Key*	- and **Value*	- or leave both empty. If you specify both, the system filters group IDs based on the tag. If you leave both empty, all group IDs are queried.
	//
	// - If you specify this parameter, the value can be an empty string.
	//
	// - The value can be up to 128 characters in length. It cannot start with `aliyun` or `acs:`, and cannot contain `http://` or `https://`.
	//
	// This parameter is required.
	//
	// example:
	//
	// ServiceA
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s OnsGroupListRequestTag) String() string {
	return dara.Prettify(s)
}

func (s OnsGroupListRequestTag) GoString() string {
	return s.String()
}

func (s *OnsGroupListRequestTag) GetKey() *string {
	return s.Key
}

func (s *OnsGroupListRequestTag) GetValue() *string {
	return s.Value
}

func (s *OnsGroupListRequestTag) SetKey(v string) *OnsGroupListRequestTag {
	s.Key = &v
	return s
}

func (s *OnsGroupListRequestTag) SetValue(v string) *OnsGroupListRequestTag {
	s.Value = &v
	return s
}

func (s *OnsGroupListRequestTag) Validate() error {
	return dara.Validate(s)
}
