// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBindAxnRequest interface {
	dara.Model
	String() string
	GoString() string
	SetASRModelId(v string) *BindAxnRequest
	GetASRModelId() *string
	SetASRStatus(v bool) *BindAxnRequest
	GetASRStatus() *bool
	SetCallDisplayType(v int32) *BindAxnRequest
	GetCallDisplayType() *int32
	SetCallRestrict(v string) *BindAxnRequest
	GetCallRestrict() *string
	SetCallTimeout(v int32) *BindAxnRequest
	GetCallTimeout() *int32
	SetExpectCity(v string) *BindAxnRequest
	GetExpectCity() *string
	SetExpiration(v string) *BindAxnRequest
	GetExpiration() *string
	SetExtend(v string) *BindAxnRequest
	GetExtend() *string
	SetIsRecordingEnabled(v bool) *BindAxnRequest
	GetIsRecordingEnabled() *bool
	SetNoType(v string) *BindAxnRequest
	GetNoType() *string
	SetOutId(v string) *BindAxnRequest
	GetOutId() *string
	SetOutOrderId(v string) *BindAxnRequest
	GetOutOrderId() *string
	SetOwnerId(v int64) *BindAxnRequest
	GetOwnerId() *int64
	SetPhoneNoA(v string) *BindAxnRequest
	GetPhoneNoA() *string
	SetPhoneNoB(v string) *BindAxnRequest
	GetPhoneNoB() *string
	SetPhoneNoX(v string) *BindAxnRequest
	GetPhoneNoX() *string
	SetPoolKey(v string) *BindAxnRequest
	GetPoolKey() *string
	SetResourceOwnerAccount(v string) *BindAxnRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *BindAxnRequest
	GetResourceOwnerId() *int64
	SetRingConfig(v string) *BindAxnRequest
	GetRingConfig() *string
}

type BindAxnRequest struct {
	// The ID of the ASR model. Valid values:
	//
	// - 7ee372834d2f4cc7ac0d0ab2d0ae1aac: the ID of the general-telephone-Mandarin Chinese model.
	//
	// - 9b4afe3d224e4fa3bf963697113e2f77: the ID of the general-telephone-Cantonese model.
	//
	// - 3655a6cb94764145a1f9a38a3c3b3b4b: the ID of the general-telephone-regional accent model.
	//
	// example:
	//
	// 7ee372834d2f4cc7ac0d0ab2d0ae1aac
	ASRModelId *string `json:"ASRModelId,omitempty" xml:"ASRModelId,omitempty"`
	// The Automatic Speech Recognition (ASR) status. Valid values:
	//
	// - **false**: disables ASR. This is the default value.
	//
	// - **true**: enables ASR.
	//
	// example:
	//
	// true
	ASRStatus *bool `json:"ASRStatus,omitempty" xml:"ASRStatus,omitempty"`
	// The number display logic in the binding relationship. Fixed value: **1*	- (both the caller and the callee see the intermediate Number X).
	//
	// > Due to carrier regulatory restrictions, the setting to display the real number during a call does not take effect.
	//
	// example:
	//
	// 1
	CallDisplayType *int32 `json:"CallDisplayType,omitempty" xml:"CallDisplayType,omitempty"`
	// The status of the single-call restriction. Valid values:
	//
	// - **CONTROL_AX_DISABLE**: Number A cannot call Number X.
	//
	// - **CONTROL_BX_DISABLE**: Number B cannot call Number X.
	//
	// example:
	//
	// CONTROL_AX_DISABLE
	CallRestrict *string `json:"CallRestrict,omitempty" xml:"CallRestrict,omitempty"`
	// The ringing duration. Unit: seconds.
	//
	// example:
	//
	// 10
	CallTimeout *int32 `json:"CallTimeout,omitempty" xml:"CallTimeout,omitempty"`
	// The city specified for selecting Number X.
	//
	// > - If no available numbers in the specified city exist in the current number pool, or if this parameter is not specified, a number from another city is randomly assigned from the current number pool as Number X.
	//
	// > - If the **Number X allocation mode*	- is set to **Strict match mode*	- and no eligible numbers exist, the system returns an allocation error.
	//
	// example:
	//
	// Shanghai
	ExpectCity *string `json:"ExpectCity,omitempty" xml:"ExpectCity,omitempty"`
	// The expiration time of the binding relationship. Unit: seconds.
	//
	// > The time must be at least 60 seconds later than the current time.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2021-09-05 12:00:00
	Expiration *string `json:"Expiration,omitempty" xml:"Expiration,omitempty"`
	// The extension field.
	//
	// example:
	//
	// {}
	Extend *string `json:"Extend,omitempty" xml:"Extend,omitempty"`
	// Specifies whether to record all calls generated for this binding relationship. Valid values:
	//
	// - **true**: Records calls.
	//
	// - **false**: Does not record calls. This is the default value.
	//
	// example:
	//
	// true
	IsRecordingEnabled *bool `json:"IsRecordingEnabled,omitempty" xml:"IsRecordingEnabled,omitempty"`
	// The number type.
	//
	// > This parameter was used for the legacy Alibaba Dayu customer number type. The Dayu platform has been fully migrated to the cloud. You can ignore this parameter.
	//
	// example:
	//
	// AXB_170
	NoType *string `json:"NoType,omitempty" xml:"NoType,omitempty"`
	// The external business extension field. This parameter is returned in the call record receipt message.
	//
	// example:
	//
	// abcdef
	OutId *string `json:"OutId,omitempty" xml:"OutId,omitempty"`
	// The external business ID.
	//
	// example:
	//
	// 34553330****
	OutOrderId *string `json:"OutOrderId,omitempty" xml:"OutOrderId,omitempty"`
	OwnerId    *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// Number A of the AXN private number.
	//
	// Number A can be a mobile phone number or a landline number. If you use a landline number, you must add the area code. Do not add a hyphen between the area code and the phone number.
	//
	// This parameter is required.
	//
	// example:
	//
	// 139****0000
	PhoneNoA *string `json:"PhoneNoA,omitempty" xml:"PhoneNoA,omitempty"`
	// Number B of the AXN private number. Number B can be a mobile phone number or a landline number. If you use a landline number, you must add the area code. Do not add a hyphen between the area code and the phone number.
	//
	// > - When Number A dials Number X, the call is forwarded to Number B by default. If Number B is not set, the call cannot be connected.
	//
	// > - When Number A dials Number X, the call is forwarded to Number B only when the **Number A callback mode*	- is set to **Default mode**. If it is not set to **Default mode**, the call cannot be connected.
	//
	// > - To modify the **Number A callback mode**, go to [Number Pool Management](https://dyplsnext.console.aliyun.com/number-pool?resType=1) > filter by **AXN private number*	- > **Number Pool Management*	- > **Number A callback mode*	- > **Adjust Configuration**.
	//
	// > - To update Number B, call the [UpdateSubscription](https://www.alibabacloud.com/help/en/pnp/developer-reference/api-dyplsapi-2017-05-25-updatesubscription) operation.
	//
	// example:
	//
	// 138****0000
	PhoneNoB *string `json:"PhoneNoB,omitempty" xml:"PhoneNoB,omitempty"`
	// Number X of the AXN private number. Number X is a private number that you have [purchased](https://dyplsnext.console.aliyun.com/numberbuy?spm=a2c4g.11186623.0.0.7e6449bbtiHP8m) in the console.
	//
	// > If Number X is not specified, a number is randomly selected from the specified number pool based on the ExpectCity parameter and used as Number X.
	//
	// example:
	//
	// 139****1111
	PhoneNoX *string `json:"PhoneNoX,omitempty" xml:"PhoneNoX,omitempty"`
	// The key of the number pool. You can obtain the key on the [Number Pool Management](https://dyplsnext.console.aliyun.com/number-pool?spm=a2c4g.11186623.0.0.7e6449bbtiHP8m) page.
	//
	// example:
	//
	// FC2256****
	PoolKey              *string `json:"PoolKey,omitempty" xml:"PoolKey,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// Settings for the corporate ringtone for dial-up to Number X after the AXN privacy number is attached.
	//
	// Specify the **ringtone field*	- and the **ringtone encoding*	- for this parameter.
	//
	// Valid values for the **ringtone field**:
	//
	// - AXNRing_AB: the ringtone Settings played before the dial-up from Number A to Number X is connected (with a callback number).
	//
	// - AXNRing_A: the ringtone Settings played before the dial-up from Number A to Number X is connected (without a callback number).
	//
	// - AXNRing_N: the ringtone Settings played before the dial-up from Number N to Number X is connected.
	//
	// - AXNRing_A_PICKUP: the ringtone Settings played after the dial-up from Number A to Number X is connected.
	//
	// - AXNRing_N_PICKUP: the ringtone Settings played after the dial-up from Number N to Number X is connected.
	//
	// - CALLED_PLAY_CODE: the audio played after the callee answers the dial-up (regardless of whether Number A or Number N initiates the dial-up).
	//
	// **Ringtone encoding**:
	//
	// You can obtain the corporate ringtone encoding on the [Corporate Ringtone Management](https://dyplsnext.console.aliyun.com/number-pool/ringtone?resType=1) page in the privacy protection console.
	//
	// **Example**:
	//
	// To configure the ringtone Settings played before the dial-up from Number A to Number X is connected (without a callback number), enter "AXNRing_A": "1000****1".
	//
	// > The corporate ringtone prioritizes the ringtone Settings at the attach level. If no ringtone Settings are set at the attach level or the Settings do not take effect, the ringtone at the number pool level is used.
	//
	// example:
	//
	// {
	//
	//   "AXNRing_N": "1000****1",
	//
	//   "AXNRing_A": "1000****1"
	//
	// }
	RingConfig *string `json:"RingConfig,omitempty" xml:"RingConfig,omitempty"`
}

func (s BindAxnRequest) String() string {
	return dara.Prettify(s)
}

func (s BindAxnRequest) GoString() string {
	return s.String()
}

func (s *BindAxnRequest) GetASRModelId() *string {
	return s.ASRModelId
}

func (s *BindAxnRequest) GetASRStatus() *bool {
	return s.ASRStatus
}

func (s *BindAxnRequest) GetCallDisplayType() *int32 {
	return s.CallDisplayType
}

func (s *BindAxnRequest) GetCallRestrict() *string {
	return s.CallRestrict
}

func (s *BindAxnRequest) GetCallTimeout() *int32 {
	return s.CallTimeout
}

func (s *BindAxnRequest) GetExpectCity() *string {
	return s.ExpectCity
}

func (s *BindAxnRequest) GetExpiration() *string {
	return s.Expiration
}

func (s *BindAxnRequest) GetExtend() *string {
	return s.Extend
}

func (s *BindAxnRequest) GetIsRecordingEnabled() *bool {
	return s.IsRecordingEnabled
}

func (s *BindAxnRequest) GetNoType() *string {
	return s.NoType
}

func (s *BindAxnRequest) GetOutId() *string {
	return s.OutId
}

func (s *BindAxnRequest) GetOutOrderId() *string {
	return s.OutOrderId
}

func (s *BindAxnRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *BindAxnRequest) GetPhoneNoA() *string {
	return s.PhoneNoA
}

func (s *BindAxnRequest) GetPhoneNoB() *string {
	return s.PhoneNoB
}

func (s *BindAxnRequest) GetPhoneNoX() *string {
	return s.PhoneNoX
}

func (s *BindAxnRequest) GetPoolKey() *string {
	return s.PoolKey
}

func (s *BindAxnRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *BindAxnRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *BindAxnRequest) GetRingConfig() *string {
	return s.RingConfig
}

func (s *BindAxnRequest) SetASRModelId(v string) *BindAxnRequest {
	s.ASRModelId = &v
	return s
}

func (s *BindAxnRequest) SetASRStatus(v bool) *BindAxnRequest {
	s.ASRStatus = &v
	return s
}

func (s *BindAxnRequest) SetCallDisplayType(v int32) *BindAxnRequest {
	s.CallDisplayType = &v
	return s
}

func (s *BindAxnRequest) SetCallRestrict(v string) *BindAxnRequest {
	s.CallRestrict = &v
	return s
}

func (s *BindAxnRequest) SetCallTimeout(v int32) *BindAxnRequest {
	s.CallTimeout = &v
	return s
}

func (s *BindAxnRequest) SetExpectCity(v string) *BindAxnRequest {
	s.ExpectCity = &v
	return s
}

func (s *BindAxnRequest) SetExpiration(v string) *BindAxnRequest {
	s.Expiration = &v
	return s
}

func (s *BindAxnRequest) SetExtend(v string) *BindAxnRequest {
	s.Extend = &v
	return s
}

func (s *BindAxnRequest) SetIsRecordingEnabled(v bool) *BindAxnRequest {
	s.IsRecordingEnabled = &v
	return s
}

func (s *BindAxnRequest) SetNoType(v string) *BindAxnRequest {
	s.NoType = &v
	return s
}

func (s *BindAxnRequest) SetOutId(v string) *BindAxnRequest {
	s.OutId = &v
	return s
}

func (s *BindAxnRequest) SetOutOrderId(v string) *BindAxnRequest {
	s.OutOrderId = &v
	return s
}

func (s *BindAxnRequest) SetOwnerId(v int64) *BindAxnRequest {
	s.OwnerId = &v
	return s
}

func (s *BindAxnRequest) SetPhoneNoA(v string) *BindAxnRequest {
	s.PhoneNoA = &v
	return s
}

func (s *BindAxnRequest) SetPhoneNoB(v string) *BindAxnRequest {
	s.PhoneNoB = &v
	return s
}

func (s *BindAxnRequest) SetPhoneNoX(v string) *BindAxnRequest {
	s.PhoneNoX = &v
	return s
}

func (s *BindAxnRequest) SetPoolKey(v string) *BindAxnRequest {
	s.PoolKey = &v
	return s
}

func (s *BindAxnRequest) SetResourceOwnerAccount(v string) *BindAxnRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *BindAxnRequest) SetResourceOwnerId(v int64) *BindAxnRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *BindAxnRequest) SetRingConfig(v string) *BindAxnRequest {
	s.RingConfig = &v
	return s
}

func (s *BindAxnRequest) Validate() error {
	return dara.Validate(s)
}
