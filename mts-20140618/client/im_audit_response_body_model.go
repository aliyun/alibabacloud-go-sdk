// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iImAuditResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetImageQuotaExceed(v bool) *ImAuditResponseBody
	GetImageQuotaExceed() *bool
	SetImageResults(v *ImAuditResponseBodyImageResults) *ImAuditResponseBody
	GetImageResults() *ImAuditResponseBodyImageResults
	SetRequestId(v string) *ImAuditResponseBody
	GetRequestId() *string
	SetTextQuotaExceed(v bool) *ImAuditResponseBody
	GetTextQuotaExceed() *bool
	SetTextResults(v *ImAuditResponseBodyTextResults) *ImAuditResponseBody
	GetTextResults() *ImAuditResponseBodyTextResults
}

type ImAuditResponseBody struct {
	// Indicates whether the queries per second (QPS) limit for image moderation is exceeded. Valid values:
	//
	// - true: The limit is exceeded.
	//
	// - false: The limit is not exceeded.
	//
	// The default QPS limit for image moderation is 5.
	//
	// example:
	//
	// false
	ImageQuotaExceed *bool `json:"ImageQuotaExceed,omitempty" xml:"ImageQuotaExceed,omitempty"`
	// The image moderation results. If the call is successful (code=200), the results contain one or more elements. For more information about the parameters, see [Return data of the image and text moderation API](https://help.aliyun.com/document_detail/268644.html).
	ImageResults *ImAuditResponseBodyImageResults `json:"ImageResults,omitempty" xml:"ImageResults,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 5210DBB0-E327-4D45-ADBC-0B83C8793421
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the queries per second (QPS) limit for text moderation is exceeded. Valid values:
	//
	// - true: The limit is exceeded.
	//
	// - false: The limit is not exceeded.
	//
	// The default QPS limit for text moderation is 5.
	//
	// example:
	//
	// false
	TextQuotaExceed *bool `json:"TextQuotaExceed,omitempty" xml:"TextQuotaExceed,omitempty"`
	// The text moderation results. If the call is successful (code=200), the results contain one or more elements. For more information about the parameters, see [Return data of the image and text moderation API](https://help.aliyun.com/document_detail/268644.html).
	TextResults *ImAuditResponseBodyTextResults `json:"TextResults,omitempty" xml:"TextResults,omitempty" type:"Struct"`
}

func (s ImAuditResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ImAuditResponseBody) GoString() string {
	return s.String()
}

func (s *ImAuditResponseBody) GetImageQuotaExceed() *bool {
	return s.ImageQuotaExceed
}

func (s *ImAuditResponseBody) GetImageResults() *ImAuditResponseBodyImageResults {
	return s.ImageResults
}

func (s *ImAuditResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ImAuditResponseBody) GetTextQuotaExceed() *bool {
	return s.TextQuotaExceed
}

func (s *ImAuditResponseBody) GetTextResults() *ImAuditResponseBodyTextResults {
	return s.TextResults
}

func (s *ImAuditResponseBody) SetImageQuotaExceed(v bool) *ImAuditResponseBody {
	s.ImageQuotaExceed = &v
	return s
}

func (s *ImAuditResponseBody) SetImageResults(v *ImAuditResponseBodyImageResults) *ImAuditResponseBody {
	s.ImageResults = v
	return s
}

func (s *ImAuditResponseBody) SetRequestId(v string) *ImAuditResponseBody {
	s.RequestId = &v
	return s
}

func (s *ImAuditResponseBody) SetTextQuotaExceed(v bool) *ImAuditResponseBody {
	s.TextQuotaExceed = &v
	return s
}

func (s *ImAuditResponseBody) SetTextResults(v *ImAuditResponseBodyTextResults) *ImAuditResponseBody {
	s.TextResults = v
	return s
}

func (s *ImAuditResponseBody) Validate() error {
	if s.ImageResults != nil {
		if err := s.ImageResults.Validate(); err != nil {
			return err
		}
	}
	if s.TextResults != nil {
		if err := s.TextResults.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ImAuditResponseBodyImageResults struct {
	// The image moderation results.
	Result []*ImAuditResponseBodyImageResultsResult `json:"result,omitempty" xml:"result,omitempty" type:"Repeated"`
}

func (s ImAuditResponseBodyImageResults) String() string {
	return dara.Prettify(s)
}

func (s ImAuditResponseBodyImageResults) GoString() string {
	return s.String()
}

func (s *ImAuditResponseBodyImageResults) GetResult() []*ImAuditResponseBodyImageResultsResult {
	return s.Result
}

func (s *ImAuditResponseBodyImageResults) SetResult(v []*ImAuditResponseBodyImageResultsResult) *ImAuditResponseBodyImageResults {
	s.Result = v
	return s
}

func (s *ImAuditResponseBodyImageResults) Validate() error {
	if s.Result != nil {
		for _, item := range s.Result {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ImAuditResponseBodyImageResultsResult struct {
	// The error code, which is the same as the HTTP status code. This parameter is not returned if the operation is successful.
	//
	// example:
	//
	// 200
	Code *int64 `json:"code,omitempty" xml:"code,omitempty"`
	// The data ID of the moderated object.
	//
	// > If dataId is specified in the request parameters, the corresponding dataId is returned.
	//
	// example:
	//
	// uuid-1234-1234-1234
	DataId *string `json:"dataId,omitempty" xml:"dataId,omitempty"`
	// The additional information. In the ad scenario, this parameter may return the following content:
	//
	// hitLibInfo: the information about the custom text library that is hit by the text in the image. The value is an array. For more information about the structure, see [hitLibInfo](https://help.aliyun.com/document_detail/268644.html).
	//
	// example:
	//
	// {"hitLibInfo":[{"context":"Test video","libCode":"1234567","libName":"Similar text library a"}]}
	Extras map[string]interface{} `json:"extras,omitempty" xml:"extras,omitempty"`
	// The response message of the request.
	//
	// example:
	//
	// ok
	Msg *string `json:"msg,omitempty" xml:"msg,omitempty"`
	// The returned results. If the call is successful, the results contain one or more elements. Each element is a struct.
	Results []*ImAuditResponseBodyImageResultsResultResults `json:"results,omitempty" xml:"results,omitempty" type:"Repeated"`
	// The ID of the moderation task.
	//
	// example:
	//
	// img4wlJcb7p4wH4lAP3111111-12****
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
	// The URL of the moderated object.
	//
	// example:
	//
	// http://example.com/example-****.jpg
	Url *string `json:"url,omitempty" xml:"url,omitempty"`
}

func (s ImAuditResponseBodyImageResultsResult) String() string {
	return dara.Prettify(s)
}

func (s ImAuditResponseBodyImageResultsResult) GoString() string {
	return s.String()
}

func (s *ImAuditResponseBodyImageResultsResult) GetCode() *int64 {
	return s.Code
}

func (s *ImAuditResponseBodyImageResultsResult) GetDataId() *string {
	return s.DataId
}

func (s *ImAuditResponseBodyImageResultsResult) GetExtras() map[string]interface{} {
	return s.Extras
}

func (s *ImAuditResponseBodyImageResultsResult) GetMsg() *string {
	return s.Msg
}

func (s *ImAuditResponseBodyImageResultsResult) GetResults() []*ImAuditResponseBodyImageResultsResultResults {
	return s.Results
}

func (s *ImAuditResponseBodyImageResultsResult) GetTaskId() *string {
	return s.TaskId
}

func (s *ImAuditResponseBodyImageResultsResult) GetUrl() *string {
	return s.Url
}

func (s *ImAuditResponseBodyImageResultsResult) SetCode(v int64) *ImAuditResponseBodyImageResultsResult {
	s.Code = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResult) SetDataId(v string) *ImAuditResponseBodyImageResultsResult {
	s.DataId = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResult) SetExtras(v map[string]interface{}) *ImAuditResponseBodyImageResultsResult {
	s.Extras = v
	return s
}

func (s *ImAuditResponseBodyImageResultsResult) SetMsg(v string) *ImAuditResponseBodyImageResultsResult {
	s.Msg = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResult) SetResults(v []*ImAuditResponseBodyImageResultsResultResults) *ImAuditResponseBodyImageResultsResult {
	s.Results = v
	return s
}

func (s *ImAuditResponseBodyImageResultsResult) SetTaskId(v string) *ImAuditResponseBodyImageResultsResult {
	s.TaskId = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResult) SetUrl(v string) *ImAuditResponseBodyImageResultsResult {
	s.Url = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResult) Validate() error {
	if s.Results != nil {
		for _, item := range s.Results {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ImAuditResponseBodyImageResultsResultResults struct {
	// The category of the moderation result. The categories vary based on the moderation scenario. Details:
	//
	// - Categories for the porn scenario:
	//
	//     - normal: normal.
	//
	//     - sexy: sexy.
	//
	//     - porn: pornographic.
	//
	// - Categories for the terrorism scenario:
	//
	//     - normal: normal.
	//
	//     - bloody: bloody.
	//
	//     - explosion: explosion and smoke.
	//
	//     - outfit: special outfit.
	//
	//     - logo: special logo.
	//
	//     - weapon: weapon.
	//
	//     - politics: political content.
	//
	//     - violence: violence.
	//
	//
	//
	//     - crowd: crowd.
	//
	//     - parade: parade.
	//
	//     - carcrash: car crash.
	//
	//     - flag: flag.
	//
	//     - location: landmark.
	//
	//     - others: others.
	//
	// - Categories for the ad scenario:
	//
	//     - normal: normal.
	//
	//     - ad: other ads.
	//
	//     - politics: political content in text.
	//
	//     - porn: pornographic content in text.
	//
	//     - abuse: abusive content in text.
	//
	//     - terrorism: terrorist content in text.
	//
	//     - contraband: contraband content in text.
	//
	//     - spam: other spam content in text.
	//
	//     - npx: nuisance ad.
	//
	//     - qrcode: QR code.
	//
	//     - programCode: mini program code.
	//
	// - Categories for the qrcode scenario:
	//
	//     - normal: normal.
	//
	//     - qrcode: QR code.
	//
	//     - programCode: mini program code.
	//
	// - Categories for the live scenario:
	//
	//     - normal: normal.
	//
	//     - meaningless: no content in the image, such as a black or white screen.
	//
	//     - PIP: picture-in-picture.
	//
	//     - smoking: smoking.
	//
	//     - drivelive: in-car live streaming.
	//
	// - Categories for the logo scenario:
	//
	//     - normal: normal.
	//
	//     - TV: controlled logo.
	//
	//     - trademark: trademark.
	//
	// example:
	//
	// sexy
	Label *string `json:"Label,omitempty" xml:"Label,omitempty"`
	// The confidence level. Valid values: 0 to 100. A value of 0 indicates the lowest confidence level, and a value of 100 indicates the highest confidence level. If suggestion is pass, a higher confidence level indicates a higher probability that the content is normal. If suggestion is review or block, a lower confidence level indicates a higher probability of a content violation.
	//
	// > This value is for reference only. Do not use this value in your business logic. Use the suggestion and label (or sublabel returned by some operations) results to determine content violations.
	//
	// example:
	//
	// 91.54
	Rate *float64 `json:"Rate,omitempty" xml:"Rate,omitempty"`
	// The image moderation scenario. Valid values:
	//
	// - porn: intelligent pornography detection for images.
	//
	// - terrorism: terrorist and political content detection for images.
	//
	// - ad: ad and text violation detection.
	//
	// - qrcode: QR code detection for images.
	//
	// - live: undesirable scene detection for images.
	//
	// - logo: logo detection for images.
	//
	// example:
	//
	// porn
	Scene *string `json:"Scene,omitempty" xml:"Scene,omitempty"`
	// The recommended operation to execute. Valid values for what to do next:
	//
	// - pass: The content is normal, and no further operation is required.
	//
	// - review: The result is uncertain, and manual review is required.
	//
	// - block: The content violates regulations. Delete the content or restrict its public access.
	//
	// example:
	//
	// block
	Suggestion *string `json:"Suggestion,omitempty" xml:"Suggestion,omitempty"`
	// The temporary access URLs of each frame image after truncation. This parameter is returned if the image to be moderated is truncated because it is too long.
	Frames []*ImAuditResponseBodyImageResultsResultResultsFrames `json:"frames,omitempty" xml:"frames,omitempty" type:"Repeated"`
	// The information about the risk keywords hit by the ad text in the image. This parameter is returned when the image contains ads or text violations.
	HintWordsInfo []*ImAuditResponseBodyImageResultsResultResultsHintWordsInfo `json:"hintWordsInfo,omitempty" xml:"hintWordsInfo,omitempty" type:"Repeated"`
	// The recognized logo information. This parameter is returned when the image contains a logo.
	LogoData []*ImAuditResponseBodyImageResultsResultResultsLogoData `json:"logoData,omitempty" xml:"logoData,omitempty" type:"Repeated"`
	// ocrData
	OcrData []*string `json:"ocrData,omitempty" xml:"ocrData,omitempty" type:"Repeated"`
	// The location information of the mini program code. This parameter is returned when the image contains a mini program code.
	ProgramCodeData []*ImAuditResponseBodyImageResultsResultResultsProgramCodeData `json:"programCodeData,omitempty" xml:"programCodeData,omitempty" type:"Repeated"`
	// The text information contained in all QR codes in the image. This parameter is returned when the image contains QR codes.
	QrcodeData []*string `json:"qrcodeData,omitempty" xml:"qrcodeData,omitempty" type:"Repeated"`
	// The coordinate information of the QR codes recognized in the image.
	QrcodeLocations []*ImAuditResponseBodyImageResultsResultResultsQrcodeLocations `json:"qrcodeLocations,omitempty" xml:"qrcodeLocations,omitempty" type:"Repeated"`
	// The recognized terrorist and political content information. This parameter is returned when the image contains terrorist or political content.
	SfaceData []*ImAuditResponseBodyImageResultsResultResultsSfaceData `json:"sfaceData,omitempty" xml:"sfaceData,omitempty" type:"Repeated"`
}

func (s ImAuditResponseBodyImageResultsResultResults) String() string {
	return dara.Prettify(s)
}

func (s ImAuditResponseBodyImageResultsResultResults) GoString() string {
	return s.String()
}

func (s *ImAuditResponseBodyImageResultsResultResults) GetLabel() *string {
	return s.Label
}

func (s *ImAuditResponseBodyImageResultsResultResults) GetRate() *float64 {
	return s.Rate
}

func (s *ImAuditResponseBodyImageResultsResultResults) GetScene() *string {
	return s.Scene
}

func (s *ImAuditResponseBodyImageResultsResultResults) GetSuggestion() *string {
	return s.Suggestion
}

func (s *ImAuditResponseBodyImageResultsResultResults) GetFrames() []*ImAuditResponseBodyImageResultsResultResultsFrames {
	return s.Frames
}

func (s *ImAuditResponseBodyImageResultsResultResults) GetHintWordsInfo() []*ImAuditResponseBodyImageResultsResultResultsHintWordsInfo {
	return s.HintWordsInfo
}

func (s *ImAuditResponseBodyImageResultsResultResults) GetLogoData() []*ImAuditResponseBodyImageResultsResultResultsLogoData {
	return s.LogoData
}

func (s *ImAuditResponseBodyImageResultsResultResults) GetOcrData() []*string {
	return s.OcrData
}

func (s *ImAuditResponseBodyImageResultsResultResults) GetProgramCodeData() []*ImAuditResponseBodyImageResultsResultResultsProgramCodeData {
	return s.ProgramCodeData
}

func (s *ImAuditResponseBodyImageResultsResultResults) GetQrcodeData() []*string {
	return s.QrcodeData
}

func (s *ImAuditResponseBodyImageResultsResultResults) GetQrcodeLocations() []*ImAuditResponseBodyImageResultsResultResultsQrcodeLocations {
	return s.QrcodeLocations
}

func (s *ImAuditResponseBodyImageResultsResultResults) GetSfaceData() []*ImAuditResponseBodyImageResultsResultResultsSfaceData {
	return s.SfaceData
}

func (s *ImAuditResponseBodyImageResultsResultResults) SetLabel(v string) *ImAuditResponseBodyImageResultsResultResults {
	s.Label = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResults) SetRate(v float64) *ImAuditResponseBodyImageResultsResultResults {
	s.Rate = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResults) SetScene(v string) *ImAuditResponseBodyImageResultsResultResults {
	s.Scene = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResults) SetSuggestion(v string) *ImAuditResponseBodyImageResultsResultResults {
	s.Suggestion = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResults) SetFrames(v []*ImAuditResponseBodyImageResultsResultResultsFrames) *ImAuditResponseBodyImageResultsResultResults {
	s.Frames = v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResults) SetHintWordsInfo(v []*ImAuditResponseBodyImageResultsResultResultsHintWordsInfo) *ImAuditResponseBodyImageResultsResultResults {
	s.HintWordsInfo = v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResults) SetLogoData(v []*ImAuditResponseBodyImageResultsResultResultsLogoData) *ImAuditResponseBodyImageResultsResultResults {
	s.LogoData = v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResults) SetOcrData(v []*string) *ImAuditResponseBodyImageResultsResultResults {
	s.OcrData = v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResults) SetProgramCodeData(v []*ImAuditResponseBodyImageResultsResultResultsProgramCodeData) *ImAuditResponseBodyImageResultsResultResults {
	s.ProgramCodeData = v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResults) SetQrcodeData(v []*string) *ImAuditResponseBodyImageResultsResultResults {
	s.QrcodeData = v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResults) SetQrcodeLocations(v []*ImAuditResponseBodyImageResultsResultResultsQrcodeLocations) *ImAuditResponseBodyImageResultsResultResults {
	s.QrcodeLocations = v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResults) SetSfaceData(v []*ImAuditResponseBodyImageResultsResultResultsSfaceData) *ImAuditResponseBodyImageResultsResultResults {
	s.SfaceData = v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResults) Validate() error {
	if s.Frames != nil {
		for _, item := range s.Frames {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.HintWordsInfo != nil {
		for _, item := range s.HintWordsInfo {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.LogoData != nil {
		for _, item := range s.LogoData {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ProgramCodeData != nil {
		for _, item := range s.ProgramCodeData {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.QrcodeLocations != nil {
		for _, item := range s.QrcodeLocations {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.SfaceData != nil {
		for _, item := range s.SfaceData {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ImAuditResponseBodyImageResultsResultResultsFrames struct {
	// The confidence score. Valid values: 0 to 100. A higher confidence score indicates a higher credibility of the moderation result. Do not use this score in your business logic.
	//
	// example:
	//
	// 89.85
	Rate *float32 `json:"rate,omitempty" xml:"rate,omitempty"`
	// The temporary access URL of the truncated image. The URL is valid for 5 minutes.
	//
	// example:
	//
	// http://example.com/test-01.jpg
	Url *string `json:"url,omitempty" xml:"url,omitempty"`
}

func (s ImAuditResponseBodyImageResultsResultResultsFrames) String() string {
	return dara.Prettify(s)
}

func (s ImAuditResponseBodyImageResultsResultResultsFrames) GoString() string {
	return s.String()
}

func (s *ImAuditResponseBodyImageResultsResultResultsFrames) GetRate() *float32 {
	return s.Rate
}

func (s *ImAuditResponseBodyImageResultsResultResultsFrames) GetUrl() *string {
	return s.Url
}

func (s *ImAuditResponseBodyImageResultsResultResultsFrames) SetRate(v float32) *ImAuditResponseBodyImageResultsResultResultsFrames {
	s.Rate = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResultsFrames) SetUrl(v string) *ImAuditResponseBodyImageResultsResultResultsFrames {
	s.Url = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResultsFrames) Validate() error {
	return dara.Validate(s)
}

type ImAuditResponseBodyImageResultsResultResultsHintWordsInfo struct {
	// The content of the risk keyword hit by the text.
	//
	// example:
	//
	// Sensitive keyword
	Context *string `json:"context,omitempty" xml:"context,omitempty"`
}

func (s ImAuditResponseBodyImageResultsResultResultsHintWordsInfo) String() string {
	return dara.Prettify(s)
}

func (s ImAuditResponseBodyImageResultsResultResultsHintWordsInfo) GoString() string {
	return s.String()
}

func (s *ImAuditResponseBodyImageResultsResultResultsHintWordsInfo) GetContext() *string {
	return s.Context
}

func (s *ImAuditResponseBodyImageResultsResultResultsHintWordsInfo) SetContext(v string) *ImAuditResponseBodyImageResultsResultResultsHintWordsInfo {
	s.Context = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResultsHintWordsInfo) Validate() error {
	return dara.Validate(s)
}

type ImAuditResponseBodyImageResultsResultResultsLogoData struct {
	// The height of the logo area. Unit: pixels.
	//
	// example:
	//
	// 106
	H *float32 `json:"h,omitempty" xml:"h,omitempty"`
	// The name of the recognized logo.
	//
	// example:
	//
	// Hunan TV
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The type of the recognized logo. Valid values: TV (TV station logo).
	//
	// example:
	//
	// TV
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The width of the logo area. Unit: pixels.
	//
	// example:
	//
	// 106
	W *float32 `json:"w,omitempty" xml:"w,omitempty"`
	// The distance from the upper-left corner of the logo area to the y-axis, with the upper-left corner of the image as the coordinate origin. Unit: pixels.
	//
	// example:
	//
	// 140
	X *float32 `json:"x,omitempty" xml:"x,omitempty"`
	// The distance from the upper-left corner of the logo area to the x-axis, with the upper-left corner of the image as the coordinate origin. Unit: pixels.
	//
	// example:
	//
	// 68
	Y *float32 `json:"y,omitempty" xml:"y,omitempty"`
}

func (s ImAuditResponseBodyImageResultsResultResultsLogoData) String() string {
	return dara.Prettify(s)
}

func (s ImAuditResponseBodyImageResultsResultResultsLogoData) GoString() string {
	return s.String()
}

func (s *ImAuditResponseBodyImageResultsResultResultsLogoData) GetH() *float32 {
	return s.H
}

func (s *ImAuditResponseBodyImageResultsResultResultsLogoData) GetName() *string {
	return s.Name
}

func (s *ImAuditResponseBodyImageResultsResultResultsLogoData) GetType() *string {
	return s.Type
}

func (s *ImAuditResponseBodyImageResultsResultResultsLogoData) GetW() *float32 {
	return s.W
}

func (s *ImAuditResponseBodyImageResultsResultResultsLogoData) GetX() *float32 {
	return s.X
}

func (s *ImAuditResponseBodyImageResultsResultResultsLogoData) GetY() *float32 {
	return s.Y
}

func (s *ImAuditResponseBodyImageResultsResultResultsLogoData) SetH(v float32) *ImAuditResponseBodyImageResultsResultResultsLogoData {
	s.H = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResultsLogoData) SetName(v string) *ImAuditResponseBodyImageResultsResultResultsLogoData {
	s.Name = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResultsLogoData) SetType(v string) *ImAuditResponseBodyImageResultsResultResultsLogoData {
	s.Type = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResultsLogoData) SetW(v float32) *ImAuditResponseBodyImageResultsResultResultsLogoData {
	s.W = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResultsLogoData) SetX(v float32) *ImAuditResponseBodyImageResultsResultResultsLogoData {
	s.X = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResultsLogoData) SetY(v float32) *ImAuditResponseBodyImageResultsResultResultsLogoData {
	s.Y = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResultsLogoData) Validate() error {
	return dara.Validate(s)
}

type ImAuditResponseBodyImageResultsResultResultsProgramCodeData struct {
	// The height of the mini program code area. Unit: pixels.
	//
	// example:
	//
	// 413.0
	H *float32 `json:"h,omitempty" xml:"h,omitempty"`
	// The width of the mini program code area. Unit: pixels.
	//
	// example:
	//
	// 402.0
	W *float32 `json:"w,omitempty" xml:"w,omitempty"`
	// The distance from the upper-left corner of the mini program code area to the y-axis, with the upper-left corner of the image as the coordinate origin. Unit: pixels.
	//
	// example:
	//
	// 11.0
	X *float32 `json:"x,omitempty" xml:"x,omitempty"`
	// The distance from the upper-left corner of the mini program code area to the x-axis, with the upper-left corner of the image as the coordinate origin. Unit: pixels.
	//
	// example:
	//
	// 0.0
	Y *float32 `json:"y,omitempty" xml:"y,omitempty"`
}

func (s ImAuditResponseBodyImageResultsResultResultsProgramCodeData) String() string {
	return dara.Prettify(s)
}

func (s ImAuditResponseBodyImageResultsResultResultsProgramCodeData) GoString() string {
	return s.String()
}

func (s *ImAuditResponseBodyImageResultsResultResultsProgramCodeData) GetH() *float32 {
	return s.H
}

func (s *ImAuditResponseBodyImageResultsResultResultsProgramCodeData) GetW() *float32 {
	return s.W
}

func (s *ImAuditResponseBodyImageResultsResultResultsProgramCodeData) GetX() *float32 {
	return s.X
}

func (s *ImAuditResponseBodyImageResultsResultResultsProgramCodeData) GetY() *float32 {
	return s.Y
}

func (s *ImAuditResponseBodyImageResultsResultResultsProgramCodeData) SetH(v float32) *ImAuditResponseBodyImageResultsResultResultsProgramCodeData {
	s.H = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResultsProgramCodeData) SetW(v float32) *ImAuditResponseBodyImageResultsResultResultsProgramCodeData {
	s.W = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResultsProgramCodeData) SetX(v float32) *ImAuditResponseBodyImageResultsResultResultsProgramCodeData {
	s.X = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResultsProgramCodeData) SetY(v float32) *ImAuditResponseBodyImageResultsResultResultsProgramCodeData {
	s.Y = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResultsProgramCodeData) Validate() error {
	return dara.Validate(s)
}

type ImAuditResponseBodyImageResultsResultResultsQrcodeLocations struct {
	// The height of the QR code area. Unit: pixels.
	//
	// example:
	//
	// 413.0
	H *float32 `json:"h,omitempty" xml:"h,omitempty"`
	// The recognized QR code link.
	//
	// example:
	//
	// http://xxx
	Qrcode *string `json:"qrcode,omitempty" xml:"qrcode,omitempty"`
	// The width of the QR code area. Unit: pixels.
	//
	// example:
	//
	// 402.0
	W *float32 `json:"w,omitempty" xml:"w,omitempty"`
	// The distance from the upper-left corner of the QR code area to the y-axis, with the upper-left corner of the image as the coordinate origin. Unit: pixels.
	//
	// example:
	//
	// 11
	X *float32 `json:"x,omitempty" xml:"x,omitempty"`
	// The distance from the upper-left corner of the QR code area to the x-axis, with the upper-left corner of the image as the coordinate origin. Unit: pixels.
	//
	// example:
	//
	// 0
	Y *float32 `json:"y,omitempty" xml:"y,omitempty"`
}

func (s ImAuditResponseBodyImageResultsResultResultsQrcodeLocations) String() string {
	return dara.Prettify(s)
}

func (s ImAuditResponseBodyImageResultsResultResultsQrcodeLocations) GoString() string {
	return s.String()
}

func (s *ImAuditResponseBodyImageResultsResultResultsQrcodeLocations) GetH() *float32 {
	return s.H
}

func (s *ImAuditResponseBodyImageResultsResultResultsQrcodeLocations) GetQrcode() *string {
	return s.Qrcode
}

func (s *ImAuditResponseBodyImageResultsResultResultsQrcodeLocations) GetW() *float32 {
	return s.W
}

func (s *ImAuditResponseBodyImageResultsResultResultsQrcodeLocations) GetX() *float32 {
	return s.X
}

func (s *ImAuditResponseBodyImageResultsResultResultsQrcodeLocations) GetY() *float32 {
	return s.Y
}

func (s *ImAuditResponseBodyImageResultsResultResultsQrcodeLocations) SetH(v float32) *ImAuditResponseBodyImageResultsResultResultsQrcodeLocations {
	s.H = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResultsQrcodeLocations) SetQrcode(v string) *ImAuditResponseBodyImageResultsResultResultsQrcodeLocations {
	s.Qrcode = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResultsQrcodeLocations) SetW(v float32) *ImAuditResponseBodyImageResultsResultResultsQrcodeLocations {
	s.W = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResultsQrcodeLocations) SetX(v float32) *ImAuditResponseBodyImageResultsResultResultsQrcodeLocations {
	s.X = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResultsQrcodeLocations) SetY(v float32) *ImAuditResponseBodyImageResultsResultResultsQrcodeLocations {
	s.Y = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResultsQrcodeLocations) Validate() error {
	return dara.Validate(s)
}

type ImAuditResponseBodyImageResultsResultResultsSfaceData struct {
	// The recognized face information.
	Faces []*ImAuditResponseBodyImageResultsResultResultsSfaceDataFaces `json:"faces,omitempty" xml:"faces,omitempty" type:"Repeated"`
	// The height of the face area. Unit: pixels.
	//
	// example:
	//
	// 121
	H *float32 `json:"h,omitempty" xml:"h,omitempty"`
	// The width of the face area. Unit: pixels.
	//
	// example:
	//
	// 47
	W *float32 `json:"w,omitempty" xml:"w,omitempty"`
	// The distance from the upper-left corner of the face area to the y-axis, with the upper-left corner of the image as the coordinate origin. Unit: pixels.
	//
	// example:
	//
	// 49
	X *float32 `json:"x,omitempty" xml:"x,omitempty"`
	// The distance from the upper-left corner of the face area to the y-axis, with the upper-left corner of the image as the coordinate origin. Unit: pixels.
	//
	// example:
	//
	// 39
	Y *float32 `json:"y,omitempty" xml:"y,omitempty"`
}

func (s ImAuditResponseBodyImageResultsResultResultsSfaceData) String() string {
	return dara.Prettify(s)
}

func (s ImAuditResponseBodyImageResultsResultResultsSfaceData) GoString() string {
	return s.String()
}

func (s *ImAuditResponseBodyImageResultsResultResultsSfaceData) GetFaces() []*ImAuditResponseBodyImageResultsResultResultsSfaceDataFaces {
	return s.Faces
}

func (s *ImAuditResponseBodyImageResultsResultResultsSfaceData) GetH() *float32 {
	return s.H
}

func (s *ImAuditResponseBodyImageResultsResultResultsSfaceData) GetW() *float32 {
	return s.W
}

func (s *ImAuditResponseBodyImageResultsResultResultsSfaceData) GetX() *float32 {
	return s.X
}

func (s *ImAuditResponseBodyImageResultsResultResultsSfaceData) GetY() *float32 {
	return s.Y
}

func (s *ImAuditResponseBodyImageResultsResultResultsSfaceData) SetFaces(v []*ImAuditResponseBodyImageResultsResultResultsSfaceDataFaces) *ImAuditResponseBodyImageResultsResultResultsSfaceData {
	s.Faces = v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResultsSfaceData) SetH(v float32) *ImAuditResponseBodyImageResultsResultResultsSfaceData {
	s.H = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResultsSfaceData) SetW(v float32) *ImAuditResponseBodyImageResultsResultResultsSfaceData {
	s.W = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResultsSfaceData) SetX(v float32) *ImAuditResponseBodyImageResultsResultResultsSfaceData {
	s.X = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResultsSfaceData) SetY(v float32) *ImAuditResponseBodyImageResultsResultResultsSfaceData {
	s.Y = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResultsSfaceData) Validate() error {
	if s.Faces != nil {
		for _, item := range s.Faces {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ImAuditResponseBodyImageResultsResultResultsSfaceDataFaces struct {
	// The face ID. The value is a string.
	//
	// example:
	//
	// AliFace_0001234
	Idid *string `json:"idid,omitempty" xml:"idid,omitempty"`
	// The name of the similar person. The value is a string.
	//
	// example:
	//
	// Matched person name
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The confidence score. The value is a floating-point number. Valid values: 0 to 100. A value of 0 indicates the lowest confidence, and a value of 100 indicates the highest confidence. A higher confidence score indicates a higher credibility of the person recognition result.
	//
	// example:
	//
	// 91.54
	Re *float32 `json:"re,omitempty" xml:"re,omitempty"`
}

func (s ImAuditResponseBodyImageResultsResultResultsSfaceDataFaces) String() string {
	return dara.Prettify(s)
}

func (s ImAuditResponseBodyImageResultsResultResultsSfaceDataFaces) GoString() string {
	return s.String()
}

func (s *ImAuditResponseBodyImageResultsResultResultsSfaceDataFaces) GetIdid() *string {
	return s.Idid
}

func (s *ImAuditResponseBodyImageResultsResultResultsSfaceDataFaces) GetName() *string {
	return s.Name
}

func (s *ImAuditResponseBodyImageResultsResultResultsSfaceDataFaces) GetRe() *float32 {
	return s.Re
}

func (s *ImAuditResponseBodyImageResultsResultResultsSfaceDataFaces) SetIdid(v string) *ImAuditResponseBodyImageResultsResultResultsSfaceDataFaces {
	s.Idid = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResultsSfaceDataFaces) SetName(v string) *ImAuditResponseBodyImageResultsResultResultsSfaceDataFaces {
	s.Name = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResultsSfaceDataFaces) SetRe(v float32) *ImAuditResponseBodyImageResultsResultResultsSfaceDataFaces {
	s.Re = &v
	return s
}

func (s *ImAuditResponseBodyImageResultsResultResultsSfaceDataFaces) Validate() error {
	return dara.Validate(s)
}

type ImAuditResponseBodyTextResults struct {
	// The text moderation results.
	Result []*ImAuditResponseBodyTextResultsResult `json:"result,omitempty" xml:"result,omitempty" type:"Repeated"`
}

func (s ImAuditResponseBodyTextResults) String() string {
	return dara.Prettify(s)
}

func (s ImAuditResponseBodyTextResults) GoString() string {
	return s.String()
}

func (s *ImAuditResponseBodyTextResults) GetResult() []*ImAuditResponseBodyTextResultsResult {
	return s.Result
}

func (s *ImAuditResponseBodyTextResults) SetResult(v []*ImAuditResponseBodyTextResultsResult) *ImAuditResponseBodyTextResults {
	s.Result = v
	return s
}

func (s *ImAuditResponseBodyTextResults) Validate() error {
	if s.Result != nil {
		for _, item := range s.Result {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ImAuditResponseBodyTextResultsResult struct {
	// The error code, which is the same as the HTTP status code. For more information, see [Error codes](https://help.aliyun.com/document_detail/29254.html).
	//
	// example:
	//
	// 200
	Code *int64 `json:"code,omitempty" xml:"code,omitempty"`
	// The moderated text, which corresponds to the text to be moderated in the request.
	//
	// example:
	//
	// This is a test text.
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// The sequence number of the text.
	//
	// example:
	//
	// cfd33235-71a4-468b-8137-a5ffe323****
	DataId *string `json:"dataId,omitempty" xml:"dataId,omitempty"`
	// The response message of the request.
	//
	// example:
	//
	// OK
	Msg *string `json:"msg,omitempty" xml:"msg,omitempty"`
	// The returned results. If the call is successful (code=200), the results contain one or more elements. Each element is a struct.
	Results []*ImAuditResponseBodyTextResultsResultResults `json:"results,omitempty" xml:"results,omitempty" type:"Repeated"`
	// The ID of the moderation task.
	//
	// example:
	//
	// txt6HB8NQoEbU@5fosnj2xVEM-1t****
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
}

func (s ImAuditResponseBodyTextResultsResult) String() string {
	return dara.Prettify(s)
}

func (s ImAuditResponseBodyTextResultsResult) GoString() string {
	return s.String()
}

func (s *ImAuditResponseBodyTextResultsResult) GetCode() *int64 {
	return s.Code
}

func (s *ImAuditResponseBodyTextResultsResult) GetContent() *string {
	return s.Content
}

func (s *ImAuditResponseBodyTextResultsResult) GetDataId() *string {
	return s.DataId
}

func (s *ImAuditResponseBodyTextResultsResult) GetMsg() *string {
	return s.Msg
}

func (s *ImAuditResponseBodyTextResultsResult) GetResults() []*ImAuditResponseBodyTextResultsResultResults {
	return s.Results
}

func (s *ImAuditResponseBodyTextResultsResult) GetTaskId() *string {
	return s.TaskId
}

func (s *ImAuditResponseBodyTextResultsResult) SetCode(v int64) *ImAuditResponseBodyTextResultsResult {
	s.Code = &v
	return s
}

func (s *ImAuditResponseBodyTextResultsResult) SetContent(v string) *ImAuditResponseBodyTextResultsResult {
	s.Content = &v
	return s
}

func (s *ImAuditResponseBodyTextResultsResult) SetDataId(v string) *ImAuditResponseBodyTextResultsResult {
	s.DataId = &v
	return s
}

func (s *ImAuditResponseBodyTextResultsResult) SetMsg(v string) *ImAuditResponseBodyTextResultsResult {
	s.Msg = &v
	return s
}

func (s *ImAuditResponseBodyTextResultsResult) SetResults(v []*ImAuditResponseBodyTextResultsResultResults) *ImAuditResponseBodyTextResultsResult {
	s.Results = v
	return s
}

func (s *ImAuditResponseBodyTextResultsResult) SetTaskId(v string) *ImAuditResponseBodyTextResultsResult {
	s.TaskId = &v
	return s
}

func (s *ImAuditResponseBodyTextResultsResult) Validate() error {
	if s.Results != nil {
		for _, item := range s.Results {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ImAuditResponseBodyTextResultsResultResults struct {
	// The hit risk information. A single piece of text may hit multiple risk details.
	Details []*ImAuditResponseBodyTextResultsResultResultsDetails `json:"details,omitempty" xml:"details,omitempty" type:"Repeated"`
	// The category of the text spam detection result. Valid values:
	//
	// - normal: Normal text.
	//
	// - spam: Spam.
	//
	// - ad: Advertising.
	//
	// - politics: Political content.
	//
	// - terrorism: Terrorism.
	//
	// - abuse: Abuse.
	//
	// - porn: Pornography.
	//
	// - flood: Flooding.
	//
	// - contraband: Contraband.
	//
	// - meaningless: Meaningless content.
	//
	// - customized: Custom (for example, matched a custom keyword).
	//
	// example:
	//
	// porn
	Label *string `json:"label,omitempty" xml:"label,omitempty"`
	// The confidence level score. Valid values: 0 (lowest confidence level) to 100 (highest confidence level). If suggestion is pass, a higher confidence level indicates a higher probability that the content is normal. If suggestion is review or block, a lower confidence level indicates a higher probability of a content violation.
	//
	// > This value is for reference only. We strongly recommend that you do not use it in your business. Refer to the suggestion and label (or sublabel returned by some operations) results to determine whether there is a content violation.
	//
	// example:
	//
	// 99.90
	Rate *float64 `json:"rate,omitempty" xml:"rate,omitempty"`
	// The detection scenario.
	//
	// example:
	//
	// antispam
	Scene *string `json:"scene,omitempty" xml:"scene,omitempty"`
	// The recommended What to do next to execute. Valid values:
	//
	// - pass: The text is normal and can be directly allowed.
	//
	// - review: The text requires further manual review.
	//
	// - block: The text is non-compliant and can be directly deleted or restricted from public access.
	//
	// example:
	//
	// block
	Suggestion *string `json:"suggestion,omitempty" xml:"suggestion,omitempty"`
}

func (s ImAuditResponseBodyTextResultsResultResults) String() string {
	return dara.Prettify(s)
}

func (s ImAuditResponseBodyTextResultsResultResults) GoString() string {
	return s.String()
}

func (s *ImAuditResponseBodyTextResultsResultResults) GetDetails() []*ImAuditResponseBodyTextResultsResultResultsDetails {
	return s.Details
}

func (s *ImAuditResponseBodyTextResultsResultResults) GetLabel() *string {
	return s.Label
}

func (s *ImAuditResponseBodyTextResultsResultResults) GetRate() *float64 {
	return s.Rate
}

func (s *ImAuditResponseBodyTextResultsResultResults) GetScene() *string {
	return s.Scene
}

func (s *ImAuditResponseBodyTextResultsResultResults) GetSuggestion() *string {
	return s.Suggestion
}

func (s *ImAuditResponseBodyTextResultsResultResults) SetDetails(v []*ImAuditResponseBodyTextResultsResultResultsDetails) *ImAuditResponseBodyTextResultsResultResults {
	s.Details = v
	return s
}

func (s *ImAuditResponseBodyTextResultsResultResults) SetLabel(v string) *ImAuditResponseBodyTextResultsResultResults {
	s.Label = &v
	return s
}

func (s *ImAuditResponseBodyTextResultsResultResults) SetRate(v float64) *ImAuditResponseBodyTextResultsResultResults {
	s.Rate = &v
	return s
}

func (s *ImAuditResponseBodyTextResultsResultResults) SetScene(v string) *ImAuditResponseBodyTextResultsResultResults {
	s.Scene = &v
	return s
}

func (s *ImAuditResponseBodyTextResultsResultResults) SetSuggestion(v string) *ImAuditResponseBodyTextResultsResultResults {
	s.Suggestion = &v
	return s
}

func (s *ImAuditResponseBodyTextResultsResultResults) Validate() error {
	if s.Details != nil {
		for _, item := range s.Details {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ImAuditResponseBodyTextResultsResultResultsDetails struct {
	// The category of the risk hit by the text. Valid values:
	//
	// - spam: spam.
	//
	// - ad: ad.
	//
	// - politics: political content.
	//
	// - terrorism: terrorist content.
	//
	// - abuse: abusive content.
	//
	// - porn: pornographic content.
	//
	// - flood: flood.
	//
	// - contraband: contraband.
	//
	// - meaningless: meaningless content.
	//
	// example:
	//
	// porn
	Label *string `json:"Label,omitempty" xml:"Label,omitempty"`
	// The context information of the hit risk.
	Contexts []*ImAuditResponseBodyTextResultsResultResultsDetailsContexts `json:"contexts,omitempty" xml:"contexts,omitempty" type:"Repeated"`
}

func (s ImAuditResponseBodyTextResultsResultResultsDetails) String() string {
	return dara.Prettify(s)
}

func (s ImAuditResponseBodyTextResultsResultResultsDetails) GoString() string {
	return s.String()
}

func (s *ImAuditResponseBodyTextResultsResultResultsDetails) GetLabel() *string {
	return s.Label
}

func (s *ImAuditResponseBodyTextResultsResultResultsDetails) GetContexts() []*ImAuditResponseBodyTextResultsResultResultsDetailsContexts {
	return s.Contexts
}

func (s *ImAuditResponseBodyTextResultsResultResultsDetails) SetLabel(v string) *ImAuditResponseBodyTextResultsResultResultsDetails {
	s.Label = &v
	return s
}

func (s *ImAuditResponseBodyTextResultsResultResultsDetails) SetContexts(v []*ImAuditResponseBodyTextResultsResultResultsDetailsContexts) *ImAuditResponseBodyTextResultsResultResultsDetails {
	s.Contexts = v
	return s
}

func (s *ImAuditResponseBodyTextResultsResultResultsDetails) Validate() error {
	if s.Contexts != nil {
		for _, item := range s.Contexts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ImAuditResponseBodyTextResultsResultResultsDetailsContexts struct {
	// The risk keyword hit by the moderated text. This parameter is returned if a keyword is hit. If an algorithm model is hit, this parameter is not returned.
	//
	// example:
	//
	// Door-to-door service
	Context *string `json:"context,omitempty" xml:"context,omitempty"`
	// The code of the custom text library. This parameter is returned only when your custom text library is hit. The value is the text library code returned by the system after the risk text library is created.
	//
	// example:
	//
	// 123456
	LibCode *string `json:"libCode,omitempty" xml:"libCode,omitempty"`
	// The name of the custom text library. This parameter is returned only when a custom text library is hit. The value is the name specified when the text library is created.
	//
	// example:
	//
	// Your custom dictionary name.
	LibName *string `json:"libName,omitempty" xml:"libName,omitempty"`
	// The position of the keyword in the original text. This parameter is returned if a keyword is hit.
	Positions []*string `json:"positions,omitempty" xml:"positions,omitempty" type:"Repeated"`
	// The type of the behavior rule. This parameter is returned only when a behavior rule is hit. Valid values:
	//
	// - user_id
	//
	// - ip
	//
	// - umid
	//
	// - content
	//
	// - similar_content
	//
	// - imei
	//
	// - imsi
	//
	// example:
	//
	// ip
	RuleType *string `json:"ruleType,omitempty" xml:"ruleType,omitempty"`
}

func (s ImAuditResponseBodyTextResultsResultResultsDetailsContexts) String() string {
	return dara.Prettify(s)
}

func (s ImAuditResponseBodyTextResultsResultResultsDetailsContexts) GoString() string {
	return s.String()
}

func (s *ImAuditResponseBodyTextResultsResultResultsDetailsContexts) GetContext() *string {
	return s.Context
}

func (s *ImAuditResponseBodyTextResultsResultResultsDetailsContexts) GetLibCode() *string {
	return s.LibCode
}

func (s *ImAuditResponseBodyTextResultsResultResultsDetailsContexts) GetLibName() *string {
	return s.LibName
}

func (s *ImAuditResponseBodyTextResultsResultResultsDetailsContexts) GetPositions() []*string {
	return s.Positions
}

func (s *ImAuditResponseBodyTextResultsResultResultsDetailsContexts) GetRuleType() *string {
	return s.RuleType
}

func (s *ImAuditResponseBodyTextResultsResultResultsDetailsContexts) SetContext(v string) *ImAuditResponseBodyTextResultsResultResultsDetailsContexts {
	s.Context = &v
	return s
}

func (s *ImAuditResponseBodyTextResultsResultResultsDetailsContexts) SetLibCode(v string) *ImAuditResponseBodyTextResultsResultResultsDetailsContexts {
	s.LibCode = &v
	return s
}

func (s *ImAuditResponseBodyTextResultsResultResultsDetailsContexts) SetLibName(v string) *ImAuditResponseBodyTextResultsResultResultsDetailsContexts {
	s.LibName = &v
	return s
}

func (s *ImAuditResponseBodyTextResultsResultResultsDetailsContexts) SetPositions(v []*string) *ImAuditResponseBodyTextResultsResultResultsDetailsContexts {
	s.Positions = v
	return s
}

func (s *ImAuditResponseBodyTextResultsResultResultsDetailsContexts) SetRuleType(v string) *ImAuditResponseBodyTextResultsResultResultsDetailsContexts {
	s.RuleType = &v
	return s
}

func (s *ImAuditResponseBodyTextResultsResultResultsDetailsContexts) Validate() error {
	return dara.Validate(s)
}
