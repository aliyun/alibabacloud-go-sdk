// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAsrConfigResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetAsrConfigResponseBody
	GetCode() *string
	SetData(v *GetAsrConfigResponseBodyData) *GetAsrConfigResponseBody
	GetData() *GetAsrConfigResponseBodyData
	SetErrorMsg(v string) *GetAsrConfigResponseBody
	GetErrorMsg() *string
	SetHttpStatusCode(v int32) *GetAsrConfigResponseBody
	GetHttpStatusCode() *int32
	SetRequestId(v string) *GetAsrConfigResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetAsrConfigResponseBody
	GetSuccess() *bool
}

type GetAsrConfigResponseBody struct {
	// The status code.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned data.
	Data *GetAsrConfigResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The error message.
	//
	// example:
	//
	// Not Found
	ErrorMsg *string `json:"ErrorMsg,omitempty" xml:"ErrorMsg,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 14C39896-AE6D-4643-9C9A-E0566B2C2DDD
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetAsrConfigResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAsrConfigResponseBody) GoString() string {
	return s.String()
}

func (s *GetAsrConfigResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetAsrConfigResponseBody) GetData() *GetAsrConfigResponseBodyData {
	return s.Data
}

func (s *GetAsrConfigResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetAsrConfigResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetAsrConfigResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAsrConfigResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetAsrConfigResponseBody) SetCode(v string) *GetAsrConfigResponseBody {
	s.Code = &v
	return s
}

func (s *GetAsrConfigResponseBody) SetData(v *GetAsrConfigResponseBodyData) *GetAsrConfigResponseBody {
	s.Data = v
	return s
}

func (s *GetAsrConfigResponseBody) SetErrorMsg(v string) *GetAsrConfigResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetAsrConfigResponseBody) SetHttpStatusCode(v int32) *GetAsrConfigResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetAsrConfigResponseBody) SetRequestId(v string) *GetAsrConfigResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAsrConfigResponseBody) SetSuccess(v bool) *GetAsrConfigResponseBody {
	s.Success = &v
	return s
}

func (s *GetAsrConfigResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAsrConfigResponseBodyData struct {
	// The engine.
	//
	// example:
	//
	// your-app-key
	AppKey *string `json:"AppKey,omitempty" xml:"AppKey,omitempty"`
	// The ID of the ASR acoustic model.
	//
	// example:
	//
	// 3b1d3031-8b6e-460a-8640-d330f2ca50b8
	AsrAcousticModelId *string `json:"AsrAcousticModelId,omitempty" xml:"AsrAcousticModelId,omitempty"`
	// The ID of the ASR class hotword.
	//
	// example:
	//
	// 3b1d3031-8b6e-460a-8640-d330f2ca50b8
	AsrClassVocabularyId *string `json:"AsrClassVocabularyId,omitempty" xml:"AsrClassVocabularyId,omitempty"`
	// Indicates whether the ASR context is enabled.
	//
	// example:
	//
	// true
	AsrContextEnabled *string `json:"AsrContextEnabled,omitempty" xml:"AsrContextEnabled,omitempty"`
	// The ID of the ASR dataset.
	//
	// example:
	//
	// 3b1d3031-8b6e-460a-8640-d330f2ca50b8
	AsrCustomizationId *string `json:"AsrCustomizationId,omitempty" xml:"AsrCustomizationId,omitempty"`
	// The ASR error correction dictionary.
	//
	// example:
	//
	// [{"correctedText":"Hello","misrecognizedText":"Hi"}]
	AsrOverrides *string `json:"AsrOverrides,omitempty" xml:"AsrOverrides,omitempty"`
	// The ID of the ASR error correction dictionary.
	//
	// example:
	//
	// 94001ae8-72fd-4f93-84dc-e58e2b20363b
	AsrOverridesUuid *string `json:"AsrOverridesUuid,omitempty" xml:"AsrOverridesUuid,omitempty"`
	// The hotword ID. You can view the ASR hotword ID on the [ASR Hotword Management page](https://aiccs.console.aliyun.com/sentence/vocab?spm=a2c4g.11186623.0.0.7f9bf965IKBpsi).
	//
	// example:
	//
	// 3b1d3031-8b6e-460a-8640-d330f2ca50b8
	AsrVocabularyId *string `json:"AsrVocabularyId,omitempty" xml:"AsrVocabularyId,omitempty"`
	// The speech engine.
	//
	// example:
	//
	// ali
	Engine *string `json:"Engine,omitempty" xml:"Engine,omitempty"`
	// The parameters of the iFLYTEK engine.
	//
	// example:
	//
	// EngineXufei
	EngineXufei *string `json:"EngineXufei,omitempty" xml:"EngineXufei,omitempty"`
	// NluServiceType
	//
	// example:
	//
	// Authorized
	NlsServiceType *string `json:"NlsServiceType,omitempty" xml:"NlsServiceType,omitempty"`
}

func (s GetAsrConfigResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetAsrConfigResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetAsrConfigResponseBodyData) GetAppKey() *string {
	return s.AppKey
}

func (s *GetAsrConfigResponseBodyData) GetAsrAcousticModelId() *string {
	return s.AsrAcousticModelId
}

func (s *GetAsrConfigResponseBodyData) GetAsrClassVocabularyId() *string {
	return s.AsrClassVocabularyId
}

func (s *GetAsrConfigResponseBodyData) GetAsrContextEnabled() *string {
	return s.AsrContextEnabled
}

func (s *GetAsrConfigResponseBodyData) GetAsrCustomizationId() *string {
	return s.AsrCustomizationId
}

func (s *GetAsrConfigResponseBodyData) GetAsrOverrides() *string {
	return s.AsrOverrides
}

func (s *GetAsrConfigResponseBodyData) GetAsrOverridesUuid() *string {
	return s.AsrOverridesUuid
}

func (s *GetAsrConfigResponseBodyData) GetAsrVocabularyId() *string {
	return s.AsrVocabularyId
}

func (s *GetAsrConfigResponseBodyData) GetEngine() *string {
	return s.Engine
}

func (s *GetAsrConfigResponseBodyData) GetEngineXufei() *string {
	return s.EngineXufei
}

func (s *GetAsrConfigResponseBodyData) GetNlsServiceType() *string {
	return s.NlsServiceType
}

func (s *GetAsrConfigResponseBodyData) SetAppKey(v string) *GetAsrConfigResponseBodyData {
	s.AppKey = &v
	return s
}

func (s *GetAsrConfigResponseBodyData) SetAsrAcousticModelId(v string) *GetAsrConfigResponseBodyData {
	s.AsrAcousticModelId = &v
	return s
}

func (s *GetAsrConfigResponseBodyData) SetAsrClassVocabularyId(v string) *GetAsrConfigResponseBodyData {
	s.AsrClassVocabularyId = &v
	return s
}

func (s *GetAsrConfigResponseBodyData) SetAsrContextEnabled(v string) *GetAsrConfigResponseBodyData {
	s.AsrContextEnabled = &v
	return s
}

func (s *GetAsrConfigResponseBodyData) SetAsrCustomizationId(v string) *GetAsrConfigResponseBodyData {
	s.AsrCustomizationId = &v
	return s
}

func (s *GetAsrConfigResponseBodyData) SetAsrOverrides(v string) *GetAsrConfigResponseBodyData {
	s.AsrOverrides = &v
	return s
}

func (s *GetAsrConfigResponseBodyData) SetAsrOverridesUuid(v string) *GetAsrConfigResponseBodyData {
	s.AsrOverridesUuid = &v
	return s
}

func (s *GetAsrConfigResponseBodyData) SetAsrVocabularyId(v string) *GetAsrConfigResponseBodyData {
	s.AsrVocabularyId = &v
	return s
}

func (s *GetAsrConfigResponseBodyData) SetEngine(v string) *GetAsrConfigResponseBodyData {
	s.Engine = &v
	return s
}

func (s *GetAsrConfigResponseBodyData) SetEngineXufei(v string) *GetAsrConfigResponseBodyData {
	s.EngineXufei = &v
	return s
}

func (s *GetAsrConfigResponseBodyData) SetNlsServiceType(v string) *GetAsrConfigResponseBodyData {
	s.NlsServiceType = &v
	return s
}

func (s *GetAsrConfigResponseBodyData) Validate() error {
	return dara.Validate(s)
}
