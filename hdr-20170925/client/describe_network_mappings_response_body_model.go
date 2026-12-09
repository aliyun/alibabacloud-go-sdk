// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeNetworkMappingsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeNetworkMappingsResponseBody
	GetCode() *string
	SetMessage(v string) *DescribeNetworkMappingsResponseBody
	GetMessage() *string
	SetNetworkMappings(v *DescribeNetworkMappingsResponseBodyNetworkMappings) *DescribeNetworkMappingsResponseBody
	GetNetworkMappings() *DescribeNetworkMappingsResponseBodyNetworkMappings
	SetRequestId(v string) *DescribeNetworkMappingsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeNetworkMappingsResponseBody
	GetSuccess() *bool
}

type DescribeNetworkMappingsResponseBody struct {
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
	// The vSwitch mappings.
	NetworkMappings *DescribeNetworkMappingsResponseBodyNetworkMappings `json:"NetworkMappings,omitempty" xml:"NetworkMappings,omitempty" type:"Struct"`
	// The request ID. It is generated and passed through by the POP gateway for troubleshooting.
	//
	// example:
	//
	// 01A20C92-85F8-8883-9741-74FFCEA51C9B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call was successful. If the value is false, the gateway maps the Code and Message to an API error.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DescribeNetworkMappingsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeNetworkMappingsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeNetworkMappingsResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeNetworkMappingsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeNetworkMappingsResponseBody) GetNetworkMappings() *DescribeNetworkMappingsResponseBodyNetworkMappings {
	return s.NetworkMappings
}

func (s *DescribeNetworkMappingsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeNetworkMappingsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeNetworkMappingsResponseBody) SetCode(v string) *DescribeNetworkMappingsResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeNetworkMappingsResponseBody) SetMessage(v string) *DescribeNetworkMappingsResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeNetworkMappingsResponseBody) SetNetworkMappings(v *DescribeNetworkMappingsResponseBodyNetworkMappings) *DescribeNetworkMappingsResponseBody {
	s.NetworkMappings = v
	return s
}

func (s *DescribeNetworkMappingsResponseBody) SetRequestId(v string) *DescribeNetworkMappingsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeNetworkMappingsResponseBody) SetSuccess(v bool) *DescribeNetworkMappingsResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeNetworkMappingsResponseBody) Validate() error {
	if s.NetworkMappings != nil {
		if err := s.NetworkMappings.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeNetworkMappingsResponseBodyNetworkMappings struct {
	// The list of vSwitch mappings.
	NetworkMapping []*DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping `json:"NetworkMapping,omitempty" xml:"NetworkMapping,omitempty" type:"Repeated"`
}

func (s DescribeNetworkMappingsResponseBodyNetworkMappings) String() string {
	return dara.Prettify(s)
}

func (s DescribeNetworkMappingsResponseBodyNetworkMappings) GoString() string {
	return s.String()
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappings) GetNetworkMapping() []*DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping {
	return s.NetworkMapping
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappings) SetNetworkMapping(v []*DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) *DescribeNetworkMappingsResponseBodyNetworkMappings {
	s.NetworkMapping = v
	return s
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappings) Validate() error {
	if s.NetworkMapping != nil {
		for _, item := range s.NetworkMapping {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping struct {
	// The creation time in ISO 8601 format.
	//
	// example:
	//
	// 2026-10-15T03:37:11Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The error code returned when the mapping is inconsistent, in the format of an i18n error code key. This field is not returned by the current query operation.
	//
	// example:
	//
	// hdr.networkMapping.primaryNetworkNotExist
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The parameters attached to the error code, in JSON string format, used to fill placeholders in the error message. This field is not returned by the current query operation.
	//
	// example:
	//
	// {"primaryNetworkName":"vsw-A"}
	ErrorParams *string `json:"ErrorParams,omitempty" xml:"ErrorParams,omitempty"`
	// The network mapping ID.
	//
	// example:
	//
	// nm-000lzfxh3rh93zxxz39h
	NetworkMappingId *string `json:"NetworkMappingId,omitempty" xml:"NetworkMappingId,omitempty"`
	// The infrastructure ID of the primary site. Used for non-cloud disaster recovery.
	//
	// example:
	//
	// is-000ycsaug4umgcaacgmu
	PrimaryInfrastructureId *string `json:"PrimaryInfrastructureId,omitempty" xml:"PrimaryInfrastructureId,omitempty"`
	// The vSwitch details of the primary site.
	//
	// example:
	//
	// {\"name\":\"abc\"}
	PrimaryNetworkDetail *string `json:"PrimaryNetworkDetail,omitempty" xml:"PrimaryNetworkDetail,omitempty"`
	// The vSwitch ID of the primary site.
	//
	// example:
	//
	// vsw-bp1fzplnv9tjfhp3nd9
	PrimaryNetworkId *string `json:"PrimaryNetworkId,omitempty" xml:"PrimaryNetworkId,omitempty"`
	// The vSwitch name of the primary site.
	//
	// example:
	//
	// vsw-A
	PrimaryNetworkName *string `json:"PrimaryNetworkName,omitempty" xml:"PrimaryNetworkName,omitempty"`
	// The infrastructure ID of the secondary site. Used for non-cloud disaster recovery.
	//
	// example:
	//
	// is-0005jzh1nb1tnjhhjnt1
	SecondaryInfrastructureId *string `json:"SecondaryInfrastructureId,omitempty" xml:"SecondaryInfrastructureId,omitempty"`
	// The vSwitch details of the secondary site.
	//
	// example:
	//
	// {\"name\":\"abc\"}
	SecondaryNetworkDetail *string `json:"SecondaryNetworkDetail,omitempty" xml:"SecondaryNetworkDetail,omitempty"`
	// The vSwitch ID of the secondary site.
	//
	// example:
	//
	// vsw-j6cqa0wy6k4uqs0eyok
	SecondaryNetworkId *string `json:"SecondaryNetworkId,omitempty" xml:"SecondaryNetworkId,omitempty"`
	// The vSwitch name of the secondary site.
	//
	// example:
	//
	// vsw-B
	SecondaryNetworkName *string `json:"SecondaryNetworkName,omitempty" xml:"SecondaryNetworkName,omitempty"`
	// The site pair ID.
	//
	// example:
	//
	// s-0007l1j3pd3vpljjlpv3
	SitePairId *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
	// The resource mapping type. Valid values:
	//
	// - DR: Production to disaster recovery.
	//
	// - DRILL: Production to drill.
	//
	// example:
	//
	// DR
	SiteScopeType *string `json:"SiteScopeType,omitempty" xml:"SiteScopeType,omitempty"`
	// The mapping consistency status. Valid values:
	//
	// - compliant: Consistent.
	//
	// - notcompliant: Inconsistent.
	//
	// - creating: Creating.
	//
	// example:
	//
	// compliant
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The associated zone mapping ID.
	//
	// example:
	//
	// zm-000000000001
	ZoneMappingId *string `json:"ZoneMappingId,omitempty" xml:"ZoneMappingId,omitempty"`
}

func (s DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) String() string {
	return dara.Prettify(s)
}

func (s DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) GoString() string {
	return s.String()
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) GetCreateTime() *string {
	return s.CreateTime
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) GetErrorParams() *string {
	return s.ErrorParams
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) GetNetworkMappingId() *string {
	return s.NetworkMappingId
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) GetPrimaryInfrastructureId() *string {
	return s.PrimaryInfrastructureId
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) GetPrimaryNetworkDetail() *string {
	return s.PrimaryNetworkDetail
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) GetPrimaryNetworkId() *string {
	return s.PrimaryNetworkId
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) GetPrimaryNetworkName() *string {
	return s.PrimaryNetworkName
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) GetSecondaryInfrastructureId() *string {
	return s.SecondaryInfrastructureId
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) GetSecondaryNetworkDetail() *string {
	return s.SecondaryNetworkDetail
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) GetSecondaryNetworkId() *string {
	return s.SecondaryNetworkId
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) GetSecondaryNetworkName() *string {
	return s.SecondaryNetworkName
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) GetSitePairId() *string {
	return s.SitePairId
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) GetSiteScopeType() *string {
	return s.SiteScopeType
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) GetStatus() *string {
	return s.Status
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) GetZoneMappingId() *string {
	return s.ZoneMappingId
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) SetCreateTime(v string) *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping {
	s.CreateTime = &v
	return s
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) SetErrorCode(v string) *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping {
	s.ErrorCode = &v
	return s
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) SetErrorParams(v string) *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping {
	s.ErrorParams = &v
	return s
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) SetNetworkMappingId(v string) *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping {
	s.NetworkMappingId = &v
	return s
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) SetPrimaryInfrastructureId(v string) *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping {
	s.PrimaryInfrastructureId = &v
	return s
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) SetPrimaryNetworkDetail(v string) *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping {
	s.PrimaryNetworkDetail = &v
	return s
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) SetPrimaryNetworkId(v string) *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping {
	s.PrimaryNetworkId = &v
	return s
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) SetPrimaryNetworkName(v string) *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping {
	s.PrimaryNetworkName = &v
	return s
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) SetSecondaryInfrastructureId(v string) *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping {
	s.SecondaryInfrastructureId = &v
	return s
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) SetSecondaryNetworkDetail(v string) *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping {
	s.SecondaryNetworkDetail = &v
	return s
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) SetSecondaryNetworkId(v string) *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping {
	s.SecondaryNetworkId = &v
	return s
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) SetSecondaryNetworkName(v string) *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping {
	s.SecondaryNetworkName = &v
	return s
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) SetSitePairId(v string) *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping {
	s.SitePairId = &v
	return s
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) SetSiteScopeType(v string) *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping {
	s.SiteScopeType = &v
	return s
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) SetStatus(v string) *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping {
	s.Status = &v
	return s
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) SetZoneMappingId(v string) *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping {
	s.ZoneMappingId = &v
	return s
}

func (s *DescribeNetworkMappingsResponseBodyNetworkMappingsNetworkMapping) Validate() error {
	return dara.Validate(s)
}
