// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSiteResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeSiteResponseBody
	GetCode() *string
	SetMessage(v string) *DescribeSiteResponseBody
	GetMessage() *string
	SetName(v string) *DescribeSiteResponseBody
	GetName() *string
	SetRegionId(v string) *DescribeSiteResponseBody
	GetRegionId() *string
	SetRequestId(v string) *DescribeSiteResponseBody
	GetRequestId() *string
	SetSiteId(v string) *DescribeSiteResponseBody
	GetSiteId() *string
	SetSuccess(v bool) *DescribeSiteResponseBody
	GetSuccess() *bool
	SetType(v string) *DescribeSiteResponseBody
	GetType() *string
	SetUserSecurityGroupId(v string) *DescribeSiteResponseBody
	GetUserSecurityGroupId() *string
	SetVpcId(v string) *DescribeSiteResponseBody
	GetVpcId() *string
	SetZoneId(v string) *DescribeSiteResponseBody
	GetZoneId() *string
}

type DescribeSiteResponseBody struct {
	// The return code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The error message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The site name.
	//
	// example:
	//
	// SH
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The region ID of the site.
	//
	// example:
	//
	// cn-shanghai
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// B30A844D-E4CF-5382-A0D4-3DE76A8AD2AE
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The site ID.
	//
	// example:
	//
	// si-000bzkmmlwh01trrecuw
	SiteId *string `json:"SiteId,omitempty" xml:"SiteId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The site type.
	//
	// example:
	//
	// cloud
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The user security group ID.
	//
	// example:
	//
	// sg-bp1466glrmpqfsq4zpjs
	UserSecurityGroupId *string `json:"UserSecurityGroupId,omitempty" xml:"UserSecurityGroupId,omitempty"`
	// The VPC ID.
	//
	// example:
	//
	// vpc-bp1c3byhnaoj3u96sgk12
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
	// The zone ID.
	//
	// example:
	//
	// cn-shanghai-l
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s DescribeSiteResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeSiteResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeSiteResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeSiteResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeSiteResponseBody) GetName() *string {
	return s.Name
}

func (s *DescribeSiteResponseBody) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeSiteResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeSiteResponseBody) GetSiteId() *string {
	return s.SiteId
}

func (s *DescribeSiteResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeSiteResponseBody) GetType() *string {
	return s.Type
}

func (s *DescribeSiteResponseBody) GetUserSecurityGroupId() *string {
	return s.UserSecurityGroupId
}

func (s *DescribeSiteResponseBody) GetVpcId() *string {
	return s.VpcId
}

func (s *DescribeSiteResponseBody) GetZoneId() *string {
	return s.ZoneId
}

func (s *DescribeSiteResponseBody) SetCode(v string) *DescribeSiteResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeSiteResponseBody) SetMessage(v string) *DescribeSiteResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeSiteResponseBody) SetName(v string) *DescribeSiteResponseBody {
	s.Name = &v
	return s
}

func (s *DescribeSiteResponseBody) SetRegionId(v string) *DescribeSiteResponseBody {
	s.RegionId = &v
	return s
}

func (s *DescribeSiteResponseBody) SetRequestId(v string) *DescribeSiteResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeSiteResponseBody) SetSiteId(v string) *DescribeSiteResponseBody {
	s.SiteId = &v
	return s
}

func (s *DescribeSiteResponseBody) SetSuccess(v bool) *DescribeSiteResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeSiteResponseBody) SetType(v string) *DescribeSiteResponseBody {
	s.Type = &v
	return s
}

func (s *DescribeSiteResponseBody) SetUserSecurityGroupId(v string) *DescribeSiteResponseBody {
	s.UserSecurityGroupId = &v
	return s
}

func (s *DescribeSiteResponseBody) SetVpcId(v string) *DescribeSiteResponseBody {
	s.VpcId = &v
	return s
}

func (s *DescribeSiteResponseBody) SetZoneId(v string) *DescribeSiteResponseBody {
	s.ZoneId = &v
	return s
}

func (s *DescribeSiteResponseBody) Validate() error {
	return dara.Validate(s)
}
