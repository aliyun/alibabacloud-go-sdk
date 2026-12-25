// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBindAxbRequest interface {
	dara.Model
	String() string
	GoString() string
	SetASRModelId(v string) *BindAxbRequest
	GetASRModelId() *string
	SetASRStatus(v bool) *BindAxbRequest
	GetASRStatus() *bool
	SetCallDisplayType(v int32) *BindAxbRequest
	GetCallDisplayType() *int32
	SetCallRestrict(v string) *BindAxbRequest
	GetCallRestrict() *string
	SetCallTimeout(v int32) *BindAxbRequest
	GetCallTimeout() *int32
	SetDtmfConfig(v string) *BindAxbRequest
	GetDtmfConfig() *string
	SetExpectCity(v string) *BindAxbRequest
	GetExpectCity() *string
	SetExpiration(v string) *BindAxbRequest
	GetExpiration() *string
	SetIsRecordingEnabled(v bool) *BindAxbRequest
	GetIsRecordingEnabled() *bool
	SetOutId(v string) *BindAxbRequest
	GetOutId() *string
	SetOutOrderId(v string) *BindAxbRequest
	GetOutOrderId() *string
	SetOwnerId(v int64) *BindAxbRequest
	GetOwnerId() *int64
	SetPhoneNoA(v string) *BindAxbRequest
	GetPhoneNoA() *string
	SetPhoneNoB(v string) *BindAxbRequest
	GetPhoneNoB() *string
	SetPhoneNoX(v string) *BindAxbRequest
	GetPhoneNoX() *string
	SetPoolKey(v string) *BindAxbRequest
	GetPoolKey() *string
	SetResourceOwnerAccount(v string) *BindAxbRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *BindAxbRequest
	GetResourceOwnerId() *int64
	SetRingConfig(v string) *BindAxbRequest
	GetRingConfig() *string
}

type BindAxbRequest struct {
	// The ID of the ASR model. Valid values:
	//
	// - 7ee372834d2f4cc7ac0d0ab2d0ae1aac: General-Telephone-Mandarin Chinese model ID.
	//
	// - 9b4afe3d224e4fa3bf963697113e2f77: General-Telephone-Cantonese model ID.
	//
	// - 3655a6cb94764145a1f9a38a3c3b3b4b: General-Telephone-Regional Accent model ID.
	//
	// example:
	//
	// 7ee372834d2f4cc7ac0d0ab2d0ae1aac
	ASRModelId *string `json:"ASRModelId,omitempty" xml:"ASRModelId,omitempty"`
	// Specifies whether to enable the Automatic Speech Recognition (ASR) feature. Valid values:
	//
	// - **false**: Disables the ASR feature. This is the default value.
	//
	// - **true**: Enables the ASR feature.
	//
	// > After you enable this feature, speech in a call can be converted to text. You can obtain the text content along with the recording file. You can download the speech-to-text results in the call records. The text results are billed at CNY 0.060 per minute.
	//
	// example:
	//
	// false
	ASRStatus *bool `json:"ASRStatus,omitempty" xml:"ASRStatus,omitempty"`
	// The number display logic in the binding relationship. Set the value to **1**, which indicates that both the caller and the callee see the intermediate Number X.
	//
	// > Due to carrier regulatory restrictions, the setting to display the real number during a call does not take effect.
	//
	// example:
	//
	// 1
	CallDisplayType *int32 `json:"CallDisplayType,omitempty" xml:"CallDisplayType,omitempty"`
	// The status of the single call restriction. Valid values:
	//
	// - **CONTROL_AX_DISABLE**: Number A cannot call Number X.
	//
	// - **CONTROL_BX_DISABLE**: Number B cannot call Number X.
	//
	// example:
	//
	// CONTROL_AX_DISABLE
	CallRestrict *string `json:"CallRestrict,omitempty" xml:"CallRestrict,omitempty"`
	// The ringback duration. Unit: seconds. Valid values: 5 to 20.
	//
	// example:
	//
	// 15
	CallTimeout *int32 `json:"CallTimeout,omitempty" xml:"CallTimeout,omitempty"`
	// The Dual-Tone Multi-Frequency (DTMF) key configuration. This parameter is used when binding an AXB intermediate number. You can configure the following items:
	//
	// - endCallIvrPhoneNo: The playback target, Number A or Number B.
	//
	// - waitingDtmfTime: The maximum waiting duration after the first audio file is played. The maximum duration is 30 seconds.
	//
	// - maxLoop  dtmf: The maximum number of times the first audio file is looped when the key press does not match. The maximum number of loops is 5.
	//
	// - step1File: The name of the first audio file.
	//
	// - step2File: The name of the second audio file.
	//
	// - validKey: The valid key values. For example, 1,2 allows only two valid key values, separated by a comma (,).
	//
	// - waitingEndCall: The carrier hang-up waiting duration. The maximum waiting duration is 10 seconds.
	//
	// example:
	//
	// {
	//
	//     "endCallIvrPhoneNo":"A",
	//
	//     "waitingDtmfTime":10,
	//
	//     "maxLoop":3,
	//
	//     "step1File":"62ab72f8-4750-4234-859e-e8d678c0cad3-flow_tts_test_1.wav",
	//
	//     "step2File":"62ab72f8-4750-4234-859e-e8d678c0cad3-flow_tts_test_2.wav",
	//
	//     "validKey":"1,2",
	//
	//     "waitingEndCall":2
	//
	// }
	DtmfConfig *string `json:"DtmfConfig,omitempty" xml:"DtmfConfig,omitempty"`
	// The specified city for selecting Number X.
	//
	// > - If the specified number pool does not have a Number X in the specified city, or if the **ExpectCity*	- parameter is not specified, the system randomly assigns a number from another city in the specified number pool as Number X.
	//
	// > - If the Number X allocation mode is set to **strict match mode**, the system assigns a number from the city to which Number A belongs by default. If no number is available in that city, the binding fails. For more information about the number allocation mode, see [Configure a number pool](https://www.alibabacloud.com/help/en/pnp/user-guide/manage-phone-number-pools#section-st9-xl1-l3c).
	//
	// example:
	//
	// Beijing
	ExpectCity *string `json:"ExpectCity,omitempty" xml:"ExpectCity,omitempty"`
	// The expiration time of the number binding.
	//
	// > - The expiration time must be at least 1 minute later than the current binding time, accurate to seconds.
	//
	// >- You can manually unbind the numbers at any time before the binding expires.
	//
	// >- If you unbind the numbers during an active call, the current call is not affected.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2021-09-05 12:00:00
	Expiration *string `json:"Expiration,omitempty" xml:"Expiration,omitempty"`
	// Specifies whether to enable the call recording feature. Valid values:
	//
	// - **true**: Enables call recording.
	//
	// - **false**: Disables call recording. This is the default value.
	//
	// > After you enable the call recording feature, you can play and download voice files in the call records. Recording files are billed at CNY 0.010 per minute.
	//
	// example:
	//
	// false
	IsRecordingEnabled *bool `json:"IsRecordingEnabled,omitempty" xml:"IsRecordingEnabled,omitempty"`
	// The external business extension field. This parameter is returned in the receipt message of the call record.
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
	// Number A of the AXB intermediate number.
	//
	// >- Number A can be a **mobile phone number*	- or a **landline number**. For a landline number, include the area code without a hyphen between the area code and the landline number.
	//
	// >- If your business requires modifying a bound number, you can call the [UpdateSubscription](https://help.aliyun.com/document_detail/110253.html) operation. You can bind or unbind numbers in the console, but modifying bound numbers is not supported in the console.
	//
	// This parameter is required.
	//
	// example:
	//
	// 139****0000
	PhoneNoA *string `json:"PhoneNoA,omitempty" xml:"PhoneNoA,omitempty"`
	// Number B of the AXB intermediate number.
	//
	// >- Number B can be a **mobile phone number*	- or a **landline number**. For a landline number, include the area code without a hyphen between the area code and the landline number.
	//
	// > - If your business requires modifying a bound number, you can call the [UpdateSubscription](https://help.aliyun.com/document_detail/110253.html) operation. You can bind or unbind numbers in the console, but modifying bound numbers is not supported in the console.
	//
	// example:
	//
	// 136****0000
	PhoneNoB *string `json:"PhoneNoB,omitempty" xml:"PhoneNoB,omitempty"`
	// Number X of the AXB intermediate number.
	//
	// Number X is a [private number that you have purchased](https://dyplsnext.console.aliyun.com/numberbuy) in the console.
	//
	// > - If you do not specify Number X, the system randomly selects a number from the specified number pool based on the **ExpectCity*	- parameter value as Number X.
	//
	// > - If the specified number pool does not have a Number X in the specified city, or if the **ExpectCity*	- parameter is not specified, the system randomly assigns a number from another city in the specified number pool as Number X.
	//
	// > - If the Number X allocation mode is set to **strict match mode**, the system assigns a number from the city to which Number A belongs by default. If no number is available in that city, the binding fails. For more information about the number allocation mode, see [Configure a number pool](https://www.alibabacloud.com/help/en/pnp/user-guide/manage-phone-number-pools#section-st9-xl1-l3c).
	//
	// example:
	//
	// 171****1893
	PhoneNoX *string `json:"PhoneNoX,omitempty" xml:"PhoneNoX,omitempty"`
	// The key of the number pool.
	//
	// > You can obtain the **number pool key*	- on the [Number Pool Management](https://dyplsnext.console.aliyun.com/number-pool) page in the Phone Number privacy protection console.
	//
	// example:
	//
	// FC10000016848****
	PoolKey              *string `json:"PoolKey,omitempty" xml:"PoolKey,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The color ringtone configuration. After the AXB intermediate number is attached, this parameter specifies the enterprise color ringtone played when Number X is called. You must specify the **ringtone field*	- and the **color ringtone encoding*	- for this parameter.
	//
	// **Ringtone fields**:
	//
	// - AXBRing_A: The ringtone Settings before Number A calls Number X and the call is connected.
	//
	// - AXBRing_B: The ringtone Settings before Number B calls Number X and the call is connected.
	//
	// - AXBRing_A_PICKUP: The ringtone Settings after Number A calls Number X and the call is connected.
	//
	// - AXBRing_B_PICKUP: The ringtone Settings after Number B calls Number X and the call is connected.
	//
	// **Color ringtone encoding**: You can obtain the enterprise color ringtone encoding on the [Enterprise Color Ringtone Management](https://dyplsnext.console.aliyun.com/number-pool/ringtone?resType=1) page in the Phone Number privacy protection console.
	//
	// **Example**: To set the ringtone before Number B calls Number X and the call is connected, enter "AXBRing_B": "1000****1".
	//
	// > The enterprise color ringtone configured at the attachment level takes precedence. If it is not configured or does not take effect, the color ringtone configured at the number pool level is used.
	//
	// example:
	//
	// {
	//
	//       "AXBRing_B": "1000****1",
	//
	//       "AXBRing_A": "1000****1"
	//
	// }
	RingConfig *string `json:"RingConfig,omitempty" xml:"RingConfig,omitempty"`
}

func (s BindAxbRequest) String() string {
	return dara.Prettify(s)
}

func (s BindAxbRequest) GoString() string {
	return s.String()
}

func (s *BindAxbRequest) GetASRModelId() *string {
	return s.ASRModelId
}

func (s *BindAxbRequest) GetASRStatus() *bool {
	return s.ASRStatus
}

func (s *BindAxbRequest) GetCallDisplayType() *int32 {
	return s.CallDisplayType
}

func (s *BindAxbRequest) GetCallRestrict() *string {
	return s.CallRestrict
}

func (s *BindAxbRequest) GetCallTimeout() *int32 {
	return s.CallTimeout
}

func (s *BindAxbRequest) GetDtmfConfig() *string {
	return s.DtmfConfig
}

func (s *BindAxbRequest) GetExpectCity() *string {
	return s.ExpectCity
}

func (s *BindAxbRequest) GetExpiration() *string {
	return s.Expiration
}

func (s *BindAxbRequest) GetIsRecordingEnabled() *bool {
	return s.IsRecordingEnabled
}

func (s *BindAxbRequest) GetOutId() *string {
	return s.OutId
}

func (s *BindAxbRequest) GetOutOrderId() *string {
	return s.OutOrderId
}

func (s *BindAxbRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *BindAxbRequest) GetPhoneNoA() *string {
	return s.PhoneNoA
}

func (s *BindAxbRequest) GetPhoneNoB() *string {
	return s.PhoneNoB
}

func (s *BindAxbRequest) GetPhoneNoX() *string {
	return s.PhoneNoX
}

func (s *BindAxbRequest) GetPoolKey() *string {
	return s.PoolKey
}

func (s *BindAxbRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *BindAxbRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *BindAxbRequest) GetRingConfig() *string {
	return s.RingConfig
}

func (s *BindAxbRequest) SetASRModelId(v string) *BindAxbRequest {
	s.ASRModelId = &v
	return s
}

func (s *BindAxbRequest) SetASRStatus(v bool) *BindAxbRequest {
	s.ASRStatus = &v
	return s
}

func (s *BindAxbRequest) SetCallDisplayType(v int32) *BindAxbRequest {
	s.CallDisplayType = &v
	return s
}

func (s *BindAxbRequest) SetCallRestrict(v string) *BindAxbRequest {
	s.CallRestrict = &v
	return s
}

func (s *BindAxbRequest) SetCallTimeout(v int32) *BindAxbRequest {
	s.CallTimeout = &v
	return s
}

func (s *BindAxbRequest) SetDtmfConfig(v string) *BindAxbRequest {
	s.DtmfConfig = &v
	return s
}

func (s *BindAxbRequest) SetExpectCity(v string) *BindAxbRequest {
	s.ExpectCity = &v
	return s
}

func (s *BindAxbRequest) SetExpiration(v string) *BindAxbRequest {
	s.Expiration = &v
	return s
}

func (s *BindAxbRequest) SetIsRecordingEnabled(v bool) *BindAxbRequest {
	s.IsRecordingEnabled = &v
	return s
}

func (s *BindAxbRequest) SetOutId(v string) *BindAxbRequest {
	s.OutId = &v
	return s
}

func (s *BindAxbRequest) SetOutOrderId(v string) *BindAxbRequest {
	s.OutOrderId = &v
	return s
}

func (s *BindAxbRequest) SetOwnerId(v int64) *BindAxbRequest {
	s.OwnerId = &v
	return s
}

func (s *BindAxbRequest) SetPhoneNoA(v string) *BindAxbRequest {
	s.PhoneNoA = &v
	return s
}

func (s *BindAxbRequest) SetPhoneNoB(v string) *BindAxbRequest {
	s.PhoneNoB = &v
	return s
}

func (s *BindAxbRequest) SetPhoneNoX(v string) *BindAxbRequest {
	s.PhoneNoX = &v
	return s
}

func (s *BindAxbRequest) SetPoolKey(v string) *BindAxbRequest {
	s.PoolKey = &v
	return s
}

func (s *BindAxbRequest) SetResourceOwnerAccount(v string) *BindAxbRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *BindAxbRequest) SetResourceOwnerId(v int64) *BindAxbRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *BindAxbRequest) SetRingConfig(v string) *BindAxbRequest {
	s.RingConfig = &v
	return s
}

func (s *BindAxbRequest) Validate() error {
	return dara.Validate(s)
}
