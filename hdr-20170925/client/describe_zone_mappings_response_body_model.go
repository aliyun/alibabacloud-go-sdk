// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeZoneMappingsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeZoneMappingsResponseBody
	GetCode() *string
	SetMessage(v string) *DescribeZoneMappingsResponseBody
	GetMessage() *string
	SetRequestId(v string) *DescribeZoneMappingsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeZoneMappingsResponseBody
	GetSuccess() *bool
	SetZoneMappings(v *DescribeZoneMappingsResponseBodyZoneMappings) *DescribeZoneMappingsResponseBody
	GetZoneMappings() *DescribeZoneMappingsResponseBodyZoneMappings
}

type DescribeZoneMappingsResponseBody struct {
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
	// The request ID. This ID is generated and passed through by the POP gateway for troubleshooting.
	//
	// example:
	//
	// 01A20C92-85F8-8883-9741-74FFCEA51C9B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call is successful. If the value is false, the gateway maps the response to an API error based on the Code and Message values.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The zone mappings.
	ZoneMappings *DescribeZoneMappingsResponseBodyZoneMappings `json:"ZoneMappings,omitempty" xml:"ZoneMappings,omitempty" type:"Struct"`
}

func (s DescribeZoneMappingsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeZoneMappingsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeZoneMappingsResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeZoneMappingsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeZoneMappingsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeZoneMappingsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeZoneMappingsResponseBody) GetZoneMappings() *DescribeZoneMappingsResponseBodyZoneMappings {
	return s.ZoneMappings
}

func (s *DescribeZoneMappingsResponseBody) SetCode(v string) *DescribeZoneMappingsResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeZoneMappingsResponseBody) SetMessage(v string) *DescribeZoneMappingsResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeZoneMappingsResponseBody) SetRequestId(v string) *DescribeZoneMappingsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeZoneMappingsResponseBody) SetSuccess(v bool) *DescribeZoneMappingsResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeZoneMappingsResponseBody) SetZoneMappings(v *DescribeZoneMappingsResponseBodyZoneMappings) *DescribeZoneMappingsResponseBody {
	s.ZoneMappings = v
	return s
}

func (s *DescribeZoneMappingsResponseBody) Validate() error {
	if s.ZoneMappings != nil {
		if err := s.ZoneMappings.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeZoneMappingsResponseBodyZoneMappings struct {
	// The list of zone mappings.
	ZoneMapping []*DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping `json:"ZoneMapping,omitempty" xml:"ZoneMapping,omitempty" type:"Repeated"`
}

func (s DescribeZoneMappingsResponseBodyZoneMappings) String() string {
	return dara.Prettify(s)
}

func (s DescribeZoneMappingsResponseBodyZoneMappings) GoString() string {
	return s.String()
}

func (s *DescribeZoneMappingsResponseBodyZoneMappings) GetZoneMapping() []*DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping {
	return s.ZoneMapping
}

func (s *DescribeZoneMappingsResponseBodyZoneMappings) SetZoneMapping(v []*DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping) *DescribeZoneMappingsResponseBodyZoneMappings {
	s.ZoneMapping = v
	return s
}

func (s *DescribeZoneMappingsResponseBodyZoneMappings) Validate() error {
	if s.ZoneMapping != nil {
		for _, item := range s.ZoneMapping {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping struct {
	// The infrastructure ID of the production site. Used for non-cloud disaster recovery.
	//
	// example:
	//
	// is-000ycsaug4umgcaacgmu
	PrimaryInfrastructureId *string `json:"PrimaryInfrastructureId,omitempty" xml:"PrimaryInfrastructureId,omitempty"`
	// The region of the production site.
	//
	// example:
	//
	// cn-hangzhou
	PrimaryRegionId *string `json:"PrimaryRegionId,omitempty" xml:"PrimaryRegionId,omitempty"`
	// The zone ID of the production site.
	//
	// example:
	//
	// cn-hongkong-d
	PrimaryZoneId *string `json:"PrimaryZoneId,omitempty" xml:"PrimaryZoneId,omitempty"`
	// The zone name of the production site.
	//
	// example:
	//
	// China North 3 Zone A
	PrimaryZoneName *string `json:"PrimaryZoneName,omitempty" xml:"PrimaryZoneName,omitempty"`
	// The infrastructure ID of the disaster recovery site. Used for non-cloud disaster recovery.
	//
	// example:
	//
	// is-0005jzh1nb1tnjhhjnt1
	SecondaryInfrastructureId *string `json:"SecondaryInfrastructureId,omitempty" xml:"SecondaryInfrastructureId,omitempty"`
	// The region of the disaster recovery site.
	//
	// example:
	//
	// cn-shanghai
	SecondaryRegionId *string `json:"SecondaryRegionId,omitempty" xml:"SecondaryRegionId,omitempty"`
	// The zone ID of the disaster recovery site.
	//
	// example:
	//
	// cn-hongkong-c
	SecondaryZoneId *string `json:"SecondaryZoneId,omitempty" xml:"SecondaryZoneId,omitempty"`
	// The zone name of the disaster recovery site.
	//
	// example:
	//
	// Hong Kong Zone B
	SecondaryZoneName *string `json:"SecondaryZoneName,omitempty" xml:"SecondaryZoneName,omitempty"`
	// The site pair ID.
	//
	// example:
	//
	// s-0007l1j3pd3vpljjlpv3
	SitePairId *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
	// An unused reserved field. The value is always false.
	WillCreate *bool `json:"WillCreate,omitempty" xml:"WillCreate,omitempty"`
	// The zone mapping ID.
	//
	// example:
	//
	// zm-000zdtbvh5vnhdbbdhnv
	ZoneMappingId *string `json:"ZoneMappingId,omitempty" xml:"ZoneMappingId,omitempty"`
}

func (s DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping) String() string {
	return dara.Prettify(s)
}

func (s DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping) GoString() string {
	return s.String()
}

func (s *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping) GetPrimaryInfrastructureId() *string {
	return s.PrimaryInfrastructureId
}

func (s *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping) GetPrimaryRegionId() *string {
	return s.PrimaryRegionId
}

func (s *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping) GetPrimaryZoneId() *string {
	return s.PrimaryZoneId
}

func (s *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping) GetPrimaryZoneName() *string {
	return s.PrimaryZoneName
}

func (s *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping) GetSecondaryInfrastructureId() *string {
	return s.SecondaryInfrastructureId
}

func (s *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping) GetSecondaryRegionId() *string {
	return s.SecondaryRegionId
}

func (s *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping) GetSecondaryZoneId() *string {
	return s.SecondaryZoneId
}

func (s *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping) GetSecondaryZoneName() *string {
	return s.SecondaryZoneName
}

func (s *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping) GetSitePairId() *string {
	return s.SitePairId
}

func (s *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping) GetWillCreate() *bool {
	return s.WillCreate
}

func (s *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping) GetZoneMappingId() *string {
	return s.ZoneMappingId
}

func (s *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping) SetPrimaryInfrastructureId(v string) *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping {
	s.PrimaryInfrastructureId = &v
	return s
}

func (s *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping) SetPrimaryRegionId(v string) *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping {
	s.PrimaryRegionId = &v
	return s
}

func (s *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping) SetPrimaryZoneId(v string) *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping {
	s.PrimaryZoneId = &v
	return s
}

func (s *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping) SetPrimaryZoneName(v string) *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping {
	s.PrimaryZoneName = &v
	return s
}

func (s *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping) SetSecondaryInfrastructureId(v string) *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping {
	s.SecondaryInfrastructureId = &v
	return s
}

func (s *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping) SetSecondaryRegionId(v string) *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping {
	s.SecondaryRegionId = &v
	return s
}

func (s *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping) SetSecondaryZoneId(v string) *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping {
	s.SecondaryZoneId = &v
	return s
}

func (s *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping) SetSecondaryZoneName(v string) *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping {
	s.SecondaryZoneName = &v
	return s
}

func (s *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping) SetSitePairId(v string) *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping {
	s.SitePairId = &v
	return s
}

func (s *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping) SetWillCreate(v bool) *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping {
	s.WillCreate = &v
	return s
}

func (s *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping) SetZoneMappingId(v string) *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping {
	s.ZoneMappingId = &v
	return s
}

func (s *DescribeZoneMappingsResponseBodyZoneMappingsZoneMapping) Validate() error {
	return dara.Validate(s)
}
