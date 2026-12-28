// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCustomizedVoicesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListCustomizedVoicesResponseBodyData) *ListCustomizedVoicesResponseBody
	GetData() *ListCustomizedVoicesResponseBodyData
	SetRequestId(v string) *ListCustomizedVoicesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListCustomizedVoicesResponseBody
	GetSuccess() *bool
}

type ListCustomizedVoicesResponseBody struct {
	// The returned data.
	Data *ListCustomizedVoicesResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// ******11-DB8D-4A9A-875B-275798******
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. Valid values:
	//
	// - true: The request is successful.
	//
	// - false: The request fails.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ListCustomizedVoicesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListCustomizedVoicesResponseBody) GoString() string {
	return s.String()
}

func (s *ListCustomizedVoicesResponseBody) GetData() *ListCustomizedVoicesResponseBodyData {
	return s.Data
}

func (s *ListCustomizedVoicesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListCustomizedVoicesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListCustomizedVoicesResponseBody) SetData(v *ListCustomizedVoicesResponseBodyData) *ListCustomizedVoicesResponseBody {
	s.Data = v
	return s
}

func (s *ListCustomizedVoicesResponseBody) SetRequestId(v string) *ListCustomizedVoicesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListCustomizedVoicesResponseBody) SetSuccess(v bool) *ListCustomizedVoicesResponseBody {
	s.Success = &v
	return s
}

func (s *ListCustomizedVoicesResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListCustomizedVoicesResponseBodyData struct {
	// The list of personalized voices.
	CustomizedVoiceList []*ListCustomizedVoicesResponseBodyDataCustomizedVoiceList `json:"CustomizedVoiceList,omitempty" xml:"CustomizedVoiceList,omitempty" type:"Repeated"`
	// The total number of records.
	//
	// example:
	//
	// 41
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListCustomizedVoicesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListCustomizedVoicesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListCustomizedVoicesResponseBodyData) GetCustomizedVoiceList() []*ListCustomizedVoicesResponseBodyDataCustomizedVoiceList {
	return s.CustomizedVoiceList
}

func (s *ListCustomizedVoicesResponseBodyData) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListCustomizedVoicesResponseBodyData) SetCustomizedVoiceList(v []*ListCustomizedVoicesResponseBodyDataCustomizedVoiceList) *ListCustomizedVoicesResponseBodyData {
	s.CustomizedVoiceList = v
	return s
}

func (s *ListCustomizedVoicesResponseBodyData) SetTotalCount(v int32) *ListCustomizedVoicesResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListCustomizedVoicesResponseBodyData) Validate() error {
	if s.CustomizedVoiceList != nil {
		for _, item := range s.CustomizedVoiceList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListCustomizedVoicesResponseBodyDataCustomizedVoiceList struct {
	// The media asset ID of the demo audio.
	//
	// example:
	//
	// ****4d5e829d498aaf966b119348****
	DemoAudioMediaId *string `json:"DemoAudioMediaId,omitempty" xml:"DemoAudioMediaId,omitempty"`
	// The gender. Valid values:
	//
	// - female: Female.
	//
	// - male: Male.
	//
	// example:
	//
	// male
	Gender *string `json:"Gender,omitempty" xml:"Gender,omitempty"`
	// The ID of the voice cloning model.
	//
	// example:
	//
	// cosyvoice-v3.5-flash
	ModelId *string `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The scenario. Valid values:
	//
	// - story: Story.
	//
	// - interaction: Interaction.
	//
	// - navigation: Navigation.
	//
	// example:
	//
	// story
	Scenario *string `json:"Scenario,omitempty" xml:"Scenario,omitempty"`
	// The voice type. Valid values:
	//
	//   - Basic: Basic Edition.
	//
	//   - Standard: Standard Edition.
	//
	//   - CosyVoice: CosyVoice Edition.
	//
	// example:
	//
	// Standard
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The voice description.
	//
	// example:
	//
	// This is a personalized vocal small special
	VoiceDesc *string `json:"VoiceDesc,omitempty" xml:"VoiceDesc,omitempty"`
	// The voice ID.
	//
	// example:
	//
	// xiaozhuan
	VoiceId *string `json:"VoiceId,omitempty" xml:"VoiceId,omitempty"`
	// The voice name, which is typically in Chinese.
	//
	// example:
	//
	// The voice name.
	VoiceName *string `json:"VoiceName,omitempty" xml:"VoiceName,omitempty"`
}

func (s ListCustomizedVoicesResponseBodyDataCustomizedVoiceList) String() string {
	return dara.Prettify(s)
}

func (s ListCustomizedVoicesResponseBodyDataCustomizedVoiceList) GoString() string {
	return s.String()
}

func (s *ListCustomizedVoicesResponseBodyDataCustomizedVoiceList) GetDemoAudioMediaId() *string {
	return s.DemoAudioMediaId
}

func (s *ListCustomizedVoicesResponseBodyDataCustomizedVoiceList) GetGender() *string {
	return s.Gender
}

func (s *ListCustomizedVoicesResponseBodyDataCustomizedVoiceList) GetModelId() *string {
	return s.ModelId
}

func (s *ListCustomizedVoicesResponseBodyDataCustomizedVoiceList) GetScenario() *string {
	return s.Scenario
}

func (s *ListCustomizedVoicesResponseBodyDataCustomizedVoiceList) GetType() *string {
	return s.Type
}

func (s *ListCustomizedVoicesResponseBodyDataCustomizedVoiceList) GetVoiceDesc() *string {
	return s.VoiceDesc
}

func (s *ListCustomizedVoicesResponseBodyDataCustomizedVoiceList) GetVoiceId() *string {
	return s.VoiceId
}

func (s *ListCustomizedVoicesResponseBodyDataCustomizedVoiceList) GetVoiceName() *string {
	return s.VoiceName
}

func (s *ListCustomizedVoicesResponseBodyDataCustomizedVoiceList) SetDemoAudioMediaId(v string) *ListCustomizedVoicesResponseBodyDataCustomizedVoiceList {
	s.DemoAudioMediaId = &v
	return s
}

func (s *ListCustomizedVoicesResponseBodyDataCustomizedVoiceList) SetGender(v string) *ListCustomizedVoicesResponseBodyDataCustomizedVoiceList {
	s.Gender = &v
	return s
}

func (s *ListCustomizedVoicesResponseBodyDataCustomizedVoiceList) SetModelId(v string) *ListCustomizedVoicesResponseBodyDataCustomizedVoiceList {
	s.ModelId = &v
	return s
}

func (s *ListCustomizedVoicesResponseBodyDataCustomizedVoiceList) SetScenario(v string) *ListCustomizedVoicesResponseBodyDataCustomizedVoiceList {
	s.Scenario = &v
	return s
}

func (s *ListCustomizedVoicesResponseBodyDataCustomizedVoiceList) SetType(v string) *ListCustomizedVoicesResponseBodyDataCustomizedVoiceList {
	s.Type = &v
	return s
}

func (s *ListCustomizedVoicesResponseBodyDataCustomizedVoiceList) SetVoiceDesc(v string) *ListCustomizedVoicesResponseBodyDataCustomizedVoiceList {
	s.VoiceDesc = &v
	return s
}

func (s *ListCustomizedVoicesResponseBodyDataCustomizedVoiceList) SetVoiceId(v string) *ListCustomizedVoicesResponseBodyDataCustomizedVoiceList {
	s.VoiceId = &v
	return s
}

func (s *ListCustomizedVoicesResponseBodyDataCustomizedVoiceList) SetVoiceName(v string) *ListCustomizedVoicesResponseBodyDataCustomizedVoiceList {
	s.VoiceName = &v
	return s
}

func (s *ListCustomizedVoicesResponseBodyDataCustomizedVoiceList) Validate() error {
	return dara.Validate(s)
}
