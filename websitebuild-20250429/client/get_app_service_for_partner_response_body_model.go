// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAppServiceForPartnerResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetModule(v *GetAppServiceForPartnerResponseBodyModule) *GetAppServiceForPartnerResponseBody
	GetModule() *GetAppServiceForPartnerResponseBodyModule
	SetRequestId(v string) *GetAppServiceForPartnerResponseBody
	GetRequestId() *string
}

type GetAppServiceForPartnerResponseBody struct {
	// The details of the queried original design service order, including the business ID, status, and delivery flow association.
	Module *GetAppServiceForPartnerResponseBodyModule `json:"Module,omitempty" xml:"Module,omitempty" type:"Struct"`
	// The unique identifier of the OpenAPI request, used for log troubleshooting and joint debugging.
	//
	// example:
	//
	// 4F795B1E-6214-4B2F-8D98-308C1CD0A6DA
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetAppServiceForPartnerResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAppServiceForPartnerResponseBody) GoString() string {
	return s.String()
}

func (s *GetAppServiceForPartnerResponseBody) GetModule() *GetAppServiceForPartnerResponseBodyModule {
	return s.Module
}

func (s *GetAppServiceForPartnerResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAppServiceForPartnerResponseBody) SetModule(v *GetAppServiceForPartnerResponseBodyModule) *GetAppServiceForPartnerResponseBody {
	s.Module = v
	return s
}

func (s *GetAppServiceForPartnerResponseBody) SetRequestId(v string) *GetAppServiceForPartnerResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAppServiceForPartnerResponseBody) Validate() error {
	if s.Module != nil {
		if err := s.Module.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAppServiceForPartnerResponseBodyModule struct {
	// The ID of the original Wanxiaozhi design service order.
	//
	// example:
	//
	// WD20261218000000000001
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// The expiration time of the original design service order. The format is yyyy-MM-dd HH:mm:ss. The string does not contain a time zone offset.
	//
	// example:
	//
	// 2027-01-18 09:00:00
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The ESP service production business ID of the original design service.
	//
	// example:
	//
	// P20261218000000000001
	EspBizId *string `json:"EspBizId,omitempty" xml:"EspBizId,omitempty"`
	// The ID of the website instance bound to the original design service order.
	//
	// example:
	//
	// WS20261218000000000001
	InstanceBizId *string `json:"InstanceBizId,omitempty" xml:"InstanceBizId,omitempty"`
	// The service name recorded in the original service order.
	//
	// example:
	//
	// Website design service
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The design type, specifications, and delivery version written to the original service order when the order was placed.
	Profile *GetAppServiceForPartnerResponseBodyModuleProfile `json:"Profile,omitempty" xml:"Profile,omitempty" type:"Struct"`
	// The ID of the delivery flow saved by Wanxiaozhi. This value may be empty if the synchronization is not completed.
	//
	// example:
	//
	// flow-design-7291
	Slug *string `json:"Slug,omitempty" xml:"Slug,omitempty"`
	// The effective period of the original design service order. The format is yyyy-MM-dd HH:mm:ss. The character string does not contain a time zone offset.
	//
	// example:
	//
	// 2026-12-18 09:00:00
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The status of the original design service order. Valid values:
	//
	// - in_service: The service is in progress.
	//
	// - finished: The service is completed.
	//
	// - expired: The service has expired.
	//
	// - released: The service is released.
	//
	// example:
	//
	// in_service
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s GetAppServiceForPartnerResponseBodyModule) String() string {
	return dara.Prettify(s)
}

func (s GetAppServiceForPartnerResponseBodyModule) GoString() string {
	return s.String()
}

func (s *GetAppServiceForPartnerResponseBodyModule) GetBizId() *string {
	return s.BizId
}

func (s *GetAppServiceForPartnerResponseBodyModule) GetEndTime() *string {
	return s.EndTime
}

func (s *GetAppServiceForPartnerResponseBodyModule) GetEspBizId() *string {
	return s.EspBizId
}

func (s *GetAppServiceForPartnerResponseBodyModule) GetInstanceBizId() *string {
	return s.InstanceBizId
}

func (s *GetAppServiceForPartnerResponseBodyModule) GetName() *string {
	return s.Name
}

func (s *GetAppServiceForPartnerResponseBodyModule) GetProfile() *GetAppServiceForPartnerResponseBodyModuleProfile {
	return s.Profile
}

func (s *GetAppServiceForPartnerResponseBodyModule) GetSlug() *string {
	return s.Slug
}

func (s *GetAppServiceForPartnerResponseBodyModule) GetStartTime() *string {
	return s.StartTime
}

func (s *GetAppServiceForPartnerResponseBodyModule) GetStatus() *string {
	return s.Status
}

func (s *GetAppServiceForPartnerResponseBodyModule) SetBizId(v string) *GetAppServiceForPartnerResponseBodyModule {
	s.BizId = &v
	return s
}

func (s *GetAppServiceForPartnerResponseBodyModule) SetEndTime(v string) *GetAppServiceForPartnerResponseBodyModule {
	s.EndTime = &v
	return s
}

func (s *GetAppServiceForPartnerResponseBodyModule) SetEspBizId(v string) *GetAppServiceForPartnerResponseBodyModule {
	s.EspBizId = &v
	return s
}

func (s *GetAppServiceForPartnerResponseBodyModule) SetInstanceBizId(v string) *GetAppServiceForPartnerResponseBodyModule {
	s.InstanceBizId = &v
	return s
}

func (s *GetAppServiceForPartnerResponseBodyModule) SetName(v string) *GetAppServiceForPartnerResponseBodyModule {
	s.Name = &v
	return s
}

func (s *GetAppServiceForPartnerResponseBodyModule) SetProfile(v *GetAppServiceForPartnerResponseBodyModuleProfile) *GetAppServiceForPartnerResponseBodyModule {
	s.Profile = v
	return s
}

func (s *GetAppServiceForPartnerResponseBodyModule) SetSlug(v string) *GetAppServiceForPartnerResponseBodyModule {
	s.Slug = &v
	return s
}

func (s *GetAppServiceForPartnerResponseBodyModule) SetStartTime(v string) *GetAppServiceForPartnerResponseBodyModule {
	s.StartTime = &v
	return s
}

func (s *GetAppServiceForPartnerResponseBodyModule) SetStatus(v string) *GetAppServiceForPartnerResponseBodyModule {
	s.Status = &v
	return s
}

func (s *GetAppServiceForPartnerResponseBodyModule) Validate() error {
	if s.Profile != nil {
		if err := s.Profile.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAppServiceForPartnerResponseBodyModuleProfile struct {
	// The design delivery version recorded when the design service was purchased. Partners use this version to identify the delivery rules of the order.
	//
	// example:
	//
	// V2.0
	DesignDeliveryVersion *string `json:"DesignDeliveryVersion,omitempty" xml:"DesignDeliveryVersion,omitempty"`
	// The design type code recorded in the original service order.
	//
	// example:
	//
	// home
	DesignType *string `json:"DesignType,omitempty" xml:"DesignType,omitempty"`
	// The service specification code recorded in the original service order.
	//
	// example:
	//
	// basic
	ServiceSpec *string `json:"ServiceSpec,omitempty" xml:"ServiceSpec,omitempty"`
}

func (s GetAppServiceForPartnerResponseBodyModuleProfile) String() string {
	return dara.Prettify(s)
}

func (s GetAppServiceForPartnerResponseBodyModuleProfile) GoString() string {
	return s.String()
}

func (s *GetAppServiceForPartnerResponseBodyModuleProfile) GetDesignDeliveryVersion() *string {
	return s.DesignDeliveryVersion
}

func (s *GetAppServiceForPartnerResponseBodyModuleProfile) GetDesignType() *string {
	return s.DesignType
}

func (s *GetAppServiceForPartnerResponseBodyModuleProfile) GetServiceSpec() *string {
	return s.ServiceSpec
}

func (s *GetAppServiceForPartnerResponseBodyModuleProfile) SetDesignDeliveryVersion(v string) *GetAppServiceForPartnerResponseBodyModuleProfile {
	s.DesignDeliveryVersion = &v
	return s
}

func (s *GetAppServiceForPartnerResponseBodyModuleProfile) SetDesignType(v string) *GetAppServiceForPartnerResponseBodyModuleProfile {
	s.DesignType = &v
	return s
}

func (s *GetAppServiceForPartnerResponseBodyModuleProfile) SetServiceSpec(v string) *GetAppServiceForPartnerResponseBodyModuleProfile {
	s.ServiceSpec = &v
	return s
}

func (s *GetAppServiceForPartnerResponseBodyModuleProfile) Validate() error {
	return dara.Validate(s)
}
