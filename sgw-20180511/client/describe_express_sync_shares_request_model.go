// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeExpressSyncSharesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetExpressSyncIds(v string) *DescribeExpressSyncSharesRequest
	GetExpressSyncIds() *string
	SetIsExternal(v bool) *DescribeExpressSyncSharesRequest
	GetIsExternal() *bool
	SetSecurityToken(v string) *DescribeExpressSyncSharesRequest
	GetSecurityToken() *string
}

type DescribeExpressSyncSharesRequest struct {
	// A list of express synchronization group IDs. The IDs are separated by commas.
	//
	// This parameter is required.
	//
	// example:
	//
	// sync-0002xetjdlxne2sd***,sync-0004agfrbke1l39p***
	ExpressSyncIds *string `json:"ExpressSyncIds,omitempty" xml:"ExpressSyncIds,omitempty"`
	// Specifies whether to query the shares that have been added to the express synchronization group. Valid values:
	//
	// - true: queries the information about shares that can be added to the express synchronization group.
	//
	// - false: queries the information about shares that are in the express synchronization group.
	//
	// Default value: false.
	//
	// example:
	//
	// true
	IsExternal    *bool   `json:"IsExternal,omitempty" xml:"IsExternal,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s DescribeExpressSyncSharesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeExpressSyncSharesRequest) GoString() string {
	return s.String()
}

func (s *DescribeExpressSyncSharesRequest) GetExpressSyncIds() *string {
	return s.ExpressSyncIds
}

func (s *DescribeExpressSyncSharesRequest) GetIsExternal() *bool {
	return s.IsExternal
}

func (s *DescribeExpressSyncSharesRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeExpressSyncSharesRequest) SetExpressSyncIds(v string) *DescribeExpressSyncSharesRequest {
	s.ExpressSyncIds = &v
	return s
}

func (s *DescribeExpressSyncSharesRequest) SetIsExternal(v bool) *DescribeExpressSyncSharesRequest {
	s.IsExternal = &v
	return s
}

func (s *DescribeExpressSyncSharesRequest) SetSecurityToken(v string) *DescribeExpressSyncSharesRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeExpressSyncSharesRequest) Validate() error {
	return dara.Validate(s)
}
