// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetInstanceLicenseResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetLicense(v *GetInstanceLicenseResponseBodyLicense) *GetInstanceLicenseResponseBody
	GetLicense() *GetInstanceLicenseResponseBodyLicense
	SetRequestId(v string) *GetInstanceLicenseResponseBody
	GetRequestId() *string
}

type GetInstanceLicenseResponseBody struct {
	// The license information.
	License *GetInstanceLicenseResponseBodyLicense `json:"License,omitempty" xml:"License,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 0441BD79-92F3-53AA-8657-F8CE4A2B912A
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetInstanceLicenseResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetInstanceLicenseResponseBody) GoString() string {
	return s.String()
}

func (s *GetInstanceLicenseResponseBody) GetLicense() *GetInstanceLicenseResponseBodyLicense {
	return s.License
}

func (s *GetInstanceLicenseResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetInstanceLicenseResponseBody) SetLicense(v *GetInstanceLicenseResponseBodyLicense) *GetInstanceLicenseResponseBody {
	s.License = v
	return s
}

func (s *GetInstanceLicenseResponseBody) SetRequestId(v string) *GetInstanceLicenseResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetInstanceLicenseResponseBody) Validate() error {
	if s.License != nil {
		if err := s.License.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetInstanceLicenseResponseBodyLicense struct {
	// The edition of the license.
	//
	// example:
	//
	// free
	Edition *string `json:"Edition,omitempty" xml:"Edition,omitempty"`
	// The end date of the license validity period. The value is a UNIX timestamp.
	//
	// example:
	//
	// 1723996800000
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The detailed license information of the instance.
	InstanceLicenseDetail *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail `json:"InstanceLicenseDetail,omitempty" xml:"InstanceLicenseDetail,omitempty" type:"Struct"`
	// The billing method of the license.
	//
	// example:
	//
	// prepay
	LicenseChargeType *string `json:"LicenseChargeType,omitempty" xml:"LicenseChargeType,omitempty"`
	// The JSON string of the detailed license configuration.
	//
	// example:
	//
	// {"modules":[{"features":[{"name":"urn:alibaba:idaas:license:module:ud:customField","status":"enabled"}]……{"name":"urn:alibaba:idaas:license:tag:enterprise","status":"enabled"}],"version":"1.0"}
	LicenseConfigJson *string `json:"LicenseConfigJson,omitempty" xml:"LicenseConfigJson,omitempty"`
	// The creation time of the license. The value is a UNIX timestamp.
	//
	// example:
	//
	// 1720509699000
	LicenseCreateTime *int64 `json:"LicenseCreateTime,omitempty" xml:"LicenseCreateTime,omitempty"`
	// The unique identifier of the license.
	//
	// example:
	//
	// license_1234xxxx
	LicenseId *string `json:"LicenseId,omitempty" xml:"LicenseId,omitempty"`
	// The status of the license.
	//
	// example:
	//
	// valid
	LicenseStatus *string `json:"LicenseStatus,omitempty" xml:"LicenseStatus,omitempty"`
	// The purchase channel of the license.
	//
	// example:
	//
	// alibaba_cloud
	PurchaseChannel *string `json:"PurchaseChannel,omitempty" xml:"PurchaseChannel,omitempty"`
	// The unique identifier of the external commodity corresponding to the license.
	//
	// example:
	//
	// eiam-cn-xxxxx
	PurchaseInstanceId *string `json:"PurchaseInstanceId,omitempty" xml:"PurchaseInstanceId,omitempty"`
	// The start date of the license validity period. The value is a UNIX timestamp.
	//
	// example:
	//
	// 1720509699000
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The user quota of the license.
	//
	// example:
	//
	// 100
	UserQuota *int64 `json:"UserQuota,omitempty" xml:"UserQuota,omitempty"`
}

func (s GetInstanceLicenseResponseBodyLicense) String() string {
	return dara.Prettify(s)
}

func (s GetInstanceLicenseResponseBodyLicense) GoString() string {
	return s.String()
}

func (s *GetInstanceLicenseResponseBodyLicense) GetEdition() *string {
	return s.Edition
}

func (s *GetInstanceLicenseResponseBodyLicense) GetEndTime() *int64 {
	return s.EndTime
}

func (s *GetInstanceLicenseResponseBodyLicense) GetInstanceLicenseDetail() *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail {
	return s.InstanceLicenseDetail
}

func (s *GetInstanceLicenseResponseBodyLicense) GetLicenseChargeType() *string {
	return s.LicenseChargeType
}

func (s *GetInstanceLicenseResponseBodyLicense) GetLicenseConfigJson() *string {
	return s.LicenseConfigJson
}

func (s *GetInstanceLicenseResponseBodyLicense) GetLicenseCreateTime() *int64 {
	return s.LicenseCreateTime
}

func (s *GetInstanceLicenseResponseBodyLicense) GetLicenseId() *string {
	return s.LicenseId
}

func (s *GetInstanceLicenseResponseBodyLicense) GetLicenseStatus() *string {
	return s.LicenseStatus
}

func (s *GetInstanceLicenseResponseBodyLicense) GetPurchaseChannel() *string {
	return s.PurchaseChannel
}

func (s *GetInstanceLicenseResponseBodyLicense) GetPurchaseInstanceId() *string {
	return s.PurchaseInstanceId
}

func (s *GetInstanceLicenseResponseBodyLicense) GetStartTime() *int64 {
	return s.StartTime
}

func (s *GetInstanceLicenseResponseBodyLicense) GetUserQuota() *int64 {
	return s.UserQuota
}

func (s *GetInstanceLicenseResponseBodyLicense) SetEdition(v string) *GetInstanceLicenseResponseBodyLicense {
	s.Edition = &v
	return s
}

func (s *GetInstanceLicenseResponseBodyLicense) SetEndTime(v int64) *GetInstanceLicenseResponseBodyLicense {
	s.EndTime = &v
	return s
}

func (s *GetInstanceLicenseResponseBodyLicense) SetInstanceLicenseDetail(v *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail) *GetInstanceLicenseResponseBodyLicense {
	s.InstanceLicenseDetail = v
	return s
}

func (s *GetInstanceLicenseResponseBodyLicense) SetLicenseChargeType(v string) *GetInstanceLicenseResponseBodyLicense {
	s.LicenseChargeType = &v
	return s
}

func (s *GetInstanceLicenseResponseBodyLicense) SetLicenseConfigJson(v string) *GetInstanceLicenseResponseBodyLicense {
	s.LicenseConfigJson = &v
	return s
}

func (s *GetInstanceLicenseResponseBodyLicense) SetLicenseCreateTime(v int64) *GetInstanceLicenseResponseBodyLicense {
	s.LicenseCreateTime = &v
	return s
}

func (s *GetInstanceLicenseResponseBodyLicense) SetLicenseId(v string) *GetInstanceLicenseResponseBodyLicense {
	s.LicenseId = &v
	return s
}

func (s *GetInstanceLicenseResponseBodyLicense) SetLicenseStatus(v string) *GetInstanceLicenseResponseBodyLicense {
	s.LicenseStatus = &v
	return s
}

func (s *GetInstanceLicenseResponseBodyLicense) SetPurchaseChannel(v string) *GetInstanceLicenseResponseBodyLicense {
	s.PurchaseChannel = &v
	return s
}

func (s *GetInstanceLicenseResponseBodyLicense) SetPurchaseInstanceId(v string) *GetInstanceLicenseResponseBodyLicense {
	s.PurchaseInstanceId = &v
	return s
}

func (s *GetInstanceLicenseResponseBodyLicense) SetStartTime(v int64) *GetInstanceLicenseResponseBodyLicense {
	s.StartTime = &v
	return s
}

func (s *GetInstanceLicenseResponseBodyLicense) SetUserQuota(v int64) *GetInstanceLicenseResponseBodyLicense {
	s.UserQuota = &v
	return s
}

func (s *GetInstanceLicenseResponseBodyLicense) Validate() error {
	if s.InstanceLicenseDetail != nil {
		if err := s.InstanceLicenseDetail.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail struct {
	// The conditional access license status.
	//
	// example:
	//
	// enabled
	ConditionalAccessPolicyLicenseStatus *string `json:"ConditionalAccessPolicyLicenseStatus,omitempty" xml:"ConditionalAccessPolicyLicenseStatus,omitempty"`
	// 一级identity_gateway模块状态，enabled表示已开通，disabled表示未开通。
	//
	// example:
	//
	// enabled
	IdentityGatewayLicenseStatus *string `json:"IdentityGatewayLicenseStatus,omitempty" xml:"IdentityGatewayLicenseStatus,omitempty"`
	// The M2M license status.
	//
	// example:
	//
	// enabled
	M2mApplicationLicenseStatus *string `json:"M2mApplicationLicenseStatus,omitempty" xml:"M2mApplicationLicenseStatus,omitempty"`
	// The M2M application quota of the license.
	//
	// example:
	//
	// 2
	M2mApplicationQuota *int64 `json:"M2mApplicationQuota,omitempty" xml:"M2mApplicationQuota,omitempty"`
	// The machine identity status.
	//
	// example:
	//
	// enabled
	MimApplicationLicenseStatus *string `json:"MimApplicationLicenseStatus,omitempty" xml:"MimApplicationLicenseStatus,omitempty"`
	// The network access endpoint quota of the license.
	//
	// example:
	//
	// 1
	NetworkAccessEndpointQuota *int64 `json:"NetworkAccessEndpointQuota,omitempty" xml:"NetworkAccessEndpointQuota,omitempty"`
	// The base quota of monthly active users for PAM.
	//
	// example:
	//
	// 50
	PamActiveUserBaseQuota *int64 `json:"PamActiveUserBaseQuota,omitempty" xml:"PamActiveUserBaseQuota,omitempty"`
	// The additional quota of monthly active users purchased for PAM.
	//
	// example:
	//
	// 10
	PamActiveUserPurchasedQuota *int64 `json:"PamActiveUserPurchasedQuota,omitempty" xml:"PamActiveUserPurchasedQuota,omitempty"`
	// Specifies whether elastic billing for PAM is enabled.
	//
	// example:
	//
	// true
	PamElasticBillingEnabled *bool `json:"PamElasticBillingEnabled,omitempty" xml:"PamElasticBillingEnabled,omitempty"`
	// The Privileged Access Management (PAM) license status.
	//
	// example:
	//
	// enabled
	PamLicenseStatus *string `json:"PamLicenseStatus,omitempty" xml:"PamLicenseStatus,omitempty"`
	// The number of active users in the subscription plan.
	//
	// example:
	//
	// 100
	PrepaidActiveUserNumber *int64 `json:"PrepaidActiveUserNumber,omitempty" xml:"PrepaidActiveUserNumber,omitempty"`
	// The user quota of the license.
	//
	// example:
	//
	// 100
	UserQuota *int64 `json:"UserQuota,omitempty" xml:"UserQuota,omitempty"`
}

func (s GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail) String() string {
	return dara.Prettify(s)
}

func (s GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail) GoString() string {
	return s.String()
}

func (s *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail) GetConditionalAccessPolicyLicenseStatus() *string {
	return s.ConditionalAccessPolicyLicenseStatus
}

func (s *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail) GetIdentityGatewayLicenseStatus() *string {
	return s.IdentityGatewayLicenseStatus
}

func (s *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail) GetM2mApplicationLicenseStatus() *string {
	return s.M2mApplicationLicenseStatus
}

func (s *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail) GetM2mApplicationQuota() *int64 {
	return s.M2mApplicationQuota
}

func (s *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail) GetMimApplicationLicenseStatus() *string {
	return s.MimApplicationLicenseStatus
}

func (s *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail) GetNetworkAccessEndpointQuota() *int64 {
	return s.NetworkAccessEndpointQuota
}

func (s *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail) GetPamActiveUserBaseQuota() *int64 {
	return s.PamActiveUserBaseQuota
}

func (s *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail) GetPamActiveUserPurchasedQuota() *int64 {
	return s.PamActiveUserPurchasedQuota
}

func (s *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail) GetPamElasticBillingEnabled() *bool {
	return s.PamElasticBillingEnabled
}

func (s *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail) GetPamLicenseStatus() *string {
	return s.PamLicenseStatus
}

func (s *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail) GetPrepaidActiveUserNumber() *int64 {
	return s.PrepaidActiveUserNumber
}

func (s *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail) GetUserQuota() *int64 {
	return s.UserQuota
}

func (s *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail) SetConditionalAccessPolicyLicenseStatus(v string) *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail {
	s.ConditionalAccessPolicyLicenseStatus = &v
	return s
}

func (s *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail) SetIdentityGatewayLicenseStatus(v string) *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail {
	s.IdentityGatewayLicenseStatus = &v
	return s
}

func (s *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail) SetM2mApplicationLicenseStatus(v string) *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail {
	s.M2mApplicationLicenseStatus = &v
	return s
}

func (s *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail) SetM2mApplicationQuota(v int64) *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail {
	s.M2mApplicationQuota = &v
	return s
}

func (s *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail) SetMimApplicationLicenseStatus(v string) *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail {
	s.MimApplicationLicenseStatus = &v
	return s
}

func (s *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail) SetNetworkAccessEndpointQuota(v int64) *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail {
	s.NetworkAccessEndpointQuota = &v
	return s
}

func (s *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail) SetPamActiveUserBaseQuota(v int64) *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail {
	s.PamActiveUserBaseQuota = &v
	return s
}

func (s *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail) SetPamActiveUserPurchasedQuota(v int64) *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail {
	s.PamActiveUserPurchasedQuota = &v
	return s
}

func (s *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail) SetPamElasticBillingEnabled(v bool) *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail {
	s.PamElasticBillingEnabled = &v
	return s
}

func (s *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail) SetPamLicenseStatus(v string) *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail {
	s.PamLicenseStatus = &v
	return s
}

func (s *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail) SetPrepaidActiveUserNumber(v int64) *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail {
	s.PrepaidActiveUserNumber = &v
	return s
}

func (s *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail) SetUserQuota(v int64) *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail {
	s.UserQuota = &v
	return s
}

func (s *GetInstanceLicenseResponseBodyLicenseInstanceLicenseDetail) Validate() error {
	return dara.Validate(s)
}
