// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSitePairSecurityGroupMappingsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeSitePairSecurityGroupMappingsResponseBody
	GetCode() *string
	SetMessage(v string) *DescribeSitePairSecurityGroupMappingsResponseBody
	GetMessage() *string
	SetRequestId(v string) *DescribeSitePairSecurityGroupMappingsResponseBody
	GetRequestId() *string
	SetSecurityGroupMappings(v *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappings) *DescribeSitePairSecurityGroupMappingsResponseBody
	GetSecurityGroupMappings() *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappings
	SetSuccess(v bool) *DescribeSitePairSecurityGroupMappingsResponseBody
	GetSuccess() *bool
}

type DescribeSitePairSecurityGroupMappingsResponseBody struct {
	// The return code. The value is 200 if the call is successful, or a numeric string corresponding to the error code if the call fails.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The return message. The value is successful if the call is successful, or the error description if the call fails.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID. It is generated and passed through by the POP gateway for troubleshooting.
	//
	// example:
	//
	// 01A20C92-85F8-8883-9741-74FFCEA51C9B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The security group mappings.
	SecurityGroupMappings *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappings `json:"SecurityGroupMappings,omitempty" xml:"SecurityGroupMappings,omitempty" type:"Struct"`
	// Indicates whether the call was successful. If the value is false, the gateway maps the response to an API error based on the Code and Message.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DescribeSitePairSecurityGroupMappingsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeSitePairSecurityGroupMappingsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBody) GetSecurityGroupMappings() *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappings {
	return s.SecurityGroupMappings
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBody) SetCode(v string) *DescribeSitePairSecurityGroupMappingsResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBody) SetMessage(v string) *DescribeSitePairSecurityGroupMappingsResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBody) SetRequestId(v string) *DescribeSitePairSecurityGroupMappingsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBody) SetSecurityGroupMappings(v *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappings) *DescribeSitePairSecurityGroupMappingsResponseBody {
	s.SecurityGroupMappings = v
	return s
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBody) SetSuccess(v bool) *DescribeSitePairSecurityGroupMappingsResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBody) Validate() error {
	if s.SecurityGroupMappings != nil {
		if err := s.SecurityGroupMappings.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappings struct {
	// The list of security group mappings.
	SecurityGroupMapping []*DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping `json:"SecurityGroupMapping,omitempty" xml:"SecurityGroupMapping,omitempty" type:"Repeated"`
}

func (s DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappings) String() string {
	return dara.Prettify(s)
}

func (s DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappings) GoString() string {
	return s.String()
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappings) GetSecurityGroupMapping() []*DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping {
	return s.SecurityGroupMapping
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappings) SetSecurityGroupMapping(v []*DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappings {
	s.SecurityGroupMapping = v
	return s
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappings) Validate() error {
	if s.SecurityGroupMapping != nil {
		for _, item := range s.SecurityGroupMapping {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping struct {
	// Specifies whether to automatically synchronize security group rules. If the value is true, changes to the rules at the primary site are automatically synchronized to the secondary site. Only the synchronization direction from the primary site to the secondary site is supported.
	AutoSyncRule *bool `json:"AutoSyncRule,omitempty" xml:"AutoSyncRule,omitempty"`
	// The creation time in ISO 8601 format.
	//
	// example:
	//
	// 2026-10-15T03:37:11Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The error code returned when the mapping is inconsistent. The value is an i18n error code key. This field is not returned by the current query operation.
	//
	// example:
	//
	// hdr.securityGroupMapping.primarySecurityGroupNotExist
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The parameters attached to the error code, in JSON string format, used to fill placeholders in the error message. This field is not returned by the current query operation.
	//
	// example:
	//
	// {"primarySecurityGroupName":"sg-A"}
	ErrorParams *string `json:"ErrorParams,omitempty" xml:"ErrorParams,omitempty"`
	// The ID of the primary site infrastructure. Used for non-cloud disaster recovery.
	//
	// example:
	//
	// is-000ycsaug4umgcaacgmu
	PrimaryInfrastructureId *string `json:"PrimaryInfrastructureId,omitempty" xml:"PrimaryInfrastructureId,omitempty"`
	// The details of the primary site security group.
	//
	// example:
	//
	// {\"name\":\"abc\"}
	PrimarySecurityGroupDetail *string `json:"PrimarySecurityGroupDetail,omitempty" xml:"PrimarySecurityGroupDetail,omitempty"`
	// The ID of the primary site security group.
	//
	// example:
	//
	// sg-bp11lb79hvf513bp9z
	PrimarySecurityGroupId *string `json:"PrimarySecurityGroupId,omitempty" xml:"PrimarySecurityGroupId,omitempty"`
	// The name of the primary site security group.
	//
	// example:
	//
	// sg-A
	PrimarySecurityGroupName *string `json:"PrimarySecurityGroupName,omitempty" xml:"PrimarySecurityGroupName,omitempty"`
	// The ID of the secondary site infrastructure. Used for non-cloud disaster recovery.
	//
	// example:
	//
	// is-0005jzh1nb1tnjhhjnt1
	SecondaryInfrastructureId *string `json:"SecondaryInfrastructureId,omitempty" xml:"SecondaryInfrastructureId,omitempty"`
	// The details of the secondary site security group.
	//
	// example:
	//
	// {\"name\":\"abc\"}
	SecondarySecurityGroupDetail *string `json:"SecondarySecurityGroupDetail,omitempty" xml:"SecondarySecurityGroupDetail,omitempty"`
	// The ID of the secondary site security group.
	//
	// example:
	//
	// sg-j6ccwmiks6qgcem0ka
	SecondarySecurityGroupId *string `json:"SecondarySecurityGroupId,omitempty" xml:"SecondarySecurityGroupId,omitempty"`
	// The name of the secondary site security group.
	//
	// example:
	//
	// sg-B
	SecondarySecurityGroupName *string `json:"SecondarySecurityGroupName,omitempty" xml:"SecondarySecurityGroupName,omitempty"`
	// The ID of the security group mapping.
	//
	// example:
	//
	// nm-000s6m4oayoga6446ago
	SecurityGroupMappingId *string `json:"SecurityGroupMappingId,omitempty" xml:"SecurityGroupMappingId,omitempty"`
	// The ID of the site pair.
	//
	// example:
	//
	// s-0007l1j3pd3vpljjlpv3
	SitePairId *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
	// The resource mapping type. Valid values: DR: production to disaster recovery, and DRILL: production to drill.
	//
	// example:
	//
	// DR
	SiteScopeType *string `json:"SiteScopeType,omitempty" xml:"SiteScopeType,omitempty"`
	// The consistency status of the mapping. Valid values: compliant: consistent, notcompliant: inconsistent, and creating: creating.
	//
	// example:
	//
	// compliant
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) String() string {
	return dara.Prettify(s)
}

func (s DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) GoString() string {
	return s.String()
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) GetAutoSyncRule() *bool {
	return s.AutoSyncRule
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) GetCreateTime() *string {
	return s.CreateTime
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) GetErrorParams() *string {
	return s.ErrorParams
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) GetPrimaryInfrastructureId() *string {
	return s.PrimaryInfrastructureId
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) GetPrimarySecurityGroupDetail() *string {
	return s.PrimarySecurityGroupDetail
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) GetPrimarySecurityGroupId() *string {
	return s.PrimarySecurityGroupId
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) GetPrimarySecurityGroupName() *string {
	return s.PrimarySecurityGroupName
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) GetSecondaryInfrastructureId() *string {
	return s.SecondaryInfrastructureId
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) GetSecondarySecurityGroupDetail() *string {
	return s.SecondarySecurityGroupDetail
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) GetSecondarySecurityGroupId() *string {
	return s.SecondarySecurityGroupId
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) GetSecondarySecurityGroupName() *string {
	return s.SecondarySecurityGroupName
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) GetSecurityGroupMappingId() *string {
	return s.SecurityGroupMappingId
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) GetSitePairId() *string {
	return s.SitePairId
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) GetSiteScopeType() *string {
	return s.SiteScopeType
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) GetStatus() *string {
	return s.Status
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) SetAutoSyncRule(v bool) *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping {
	s.AutoSyncRule = &v
	return s
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) SetCreateTime(v string) *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping {
	s.CreateTime = &v
	return s
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) SetErrorCode(v string) *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping {
	s.ErrorCode = &v
	return s
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) SetErrorParams(v string) *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping {
	s.ErrorParams = &v
	return s
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) SetPrimaryInfrastructureId(v string) *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping {
	s.PrimaryInfrastructureId = &v
	return s
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) SetPrimarySecurityGroupDetail(v string) *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping {
	s.PrimarySecurityGroupDetail = &v
	return s
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) SetPrimarySecurityGroupId(v string) *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping {
	s.PrimarySecurityGroupId = &v
	return s
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) SetPrimarySecurityGroupName(v string) *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping {
	s.PrimarySecurityGroupName = &v
	return s
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) SetSecondaryInfrastructureId(v string) *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping {
	s.SecondaryInfrastructureId = &v
	return s
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) SetSecondarySecurityGroupDetail(v string) *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping {
	s.SecondarySecurityGroupDetail = &v
	return s
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) SetSecondarySecurityGroupId(v string) *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping {
	s.SecondarySecurityGroupId = &v
	return s
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) SetSecondarySecurityGroupName(v string) *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping {
	s.SecondarySecurityGroupName = &v
	return s
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) SetSecurityGroupMappingId(v string) *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping {
	s.SecurityGroupMappingId = &v
	return s
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) SetSitePairId(v string) *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping {
	s.SitePairId = &v
	return s
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) SetSiteScopeType(v string) *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping {
	s.SiteScopeType = &v
	return s
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) SetStatus(v string) *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping {
	s.Status = &v
	return s
}

func (s *DescribeSitePairSecurityGroupMappingsResponseBodySecurityGroupMappingsSecurityGroupMapping) Validate() error {
	return dara.Validate(s)
}
