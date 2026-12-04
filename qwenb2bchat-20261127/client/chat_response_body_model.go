// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iChatResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAudioFrames(v []*ChatResponseBodyAudioFrames) *ChatResponseBody
	GetAudioFrames() []*ChatResponseBodyAudioFrames
	SetCommunication(v *ChatResponseBodyCommunication) *ChatResponseBody
	GetCommunication() *ChatResponseBodyCommunication
	SetData(v *ChatResponseBodyData) *ChatResponseBody
	GetData() *ChatResponseBodyData
	SetError(v *ChatResponseBodyError) *ChatResponseBody
	GetError() *ChatResponseBodyError
	SetErrorCode(v interface{}) *ChatResponseBody
	GetErrorCode() interface{}
	SetErrorMsg(v string) *ChatResponseBody
	GetErrorMsg() *string
	SetRequestId(v string) *ChatResponseBody
	GetRequestId() *string
}

type ChatResponseBody struct {
	// After HTTP audio output is enabled, the complete JSON can return audio frames in audioFrames. When type is audio, data is Base64-encoded audio data, and last is a Boolean identifier for the final frame. When type is error, it may contain code, requestId, and message. It can be empty or omitted when no audio is available.
	AudioFrames []*ChatResponseBodyAudioFrames `json:"audioFrames,omitempty" xml:"audioFrames,omitempty" type:"Repeated"`
	// The information used to correlate response frames with the original business request and session.
	Communication *ChatResponseBodyCommunication `json:"communication,omitempty" xml:"communication,omitempty" type:"Struct"`
	// The optional business object, with fields appearing based on the actual response. For single-frame HTTP audio responses, the data field may also be a Base64 string directly. For the complete structure of polymorphic audio, refer to the operation description. Clients must not assume that all fixed fields are always present.
	Data *ChatResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The optional error object. If it appears, treat the call as failed. During the preparation phase, an error HTTP status code and JSON can be returned. For identified business errors, HTTP 200 can be retained, and an error final frame can be used after the first SSE frame is submitted. Prioritize using the HTTP X-Request-Id for correlation.
	Error *ChatResponseBodyError `json:"error,omitempty" xml:"error,omitempty" type:"Struct"`
	// The optional string or numeric value. A value of 0 indicates a successful business response. Non-zero or failure codes are treated as errors. The absence of this field does not automatically indicate a failure. You must comprehensively evaluate the error, HTTP status, and stream end frame.
	//
	// example:
	//
	// 0
	ErrorCode interface{} `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The description corresponding to the top-level business status code in the response.
	//
	// example:
	//
	// success
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The optional business request correlation ID at the top level of the response. The POP request ID is provided by the x-acs-request-id response header.
	//
	// example:
	//
	// req-example-001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ChatResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ChatResponseBody) GoString() string {
	return s.String()
}

func (s *ChatResponseBody) GetAudioFrames() []*ChatResponseBodyAudioFrames {
	return s.AudioFrames
}

func (s *ChatResponseBody) GetCommunication() *ChatResponseBodyCommunication {
	return s.Communication
}

func (s *ChatResponseBody) GetData() *ChatResponseBodyData {
	return s.Data
}

func (s *ChatResponseBody) GetError() *ChatResponseBodyError {
	return s.Error
}

func (s *ChatResponseBody) GetErrorCode() interface{} {
	return s.ErrorCode
}

func (s *ChatResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ChatResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ChatResponseBody) SetAudioFrames(v []*ChatResponseBodyAudioFrames) *ChatResponseBody {
	s.AudioFrames = v
	return s
}

func (s *ChatResponseBody) SetCommunication(v *ChatResponseBodyCommunication) *ChatResponseBody {
	s.Communication = v
	return s
}

func (s *ChatResponseBody) SetData(v *ChatResponseBodyData) *ChatResponseBody {
	s.Data = v
	return s
}

func (s *ChatResponseBody) SetError(v *ChatResponseBodyError) *ChatResponseBody {
	s.Error = v
	return s
}

func (s *ChatResponseBody) SetErrorCode(v interface{}) *ChatResponseBody {
	s.ErrorCode = v
	return s
}

func (s *ChatResponseBody) SetErrorMsg(v string) *ChatResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ChatResponseBody) SetRequestId(v string) *ChatResponseBody {
	s.RequestId = &v
	return s
}

func (s *ChatResponseBody) Validate() error {
	if s.AudioFrames != nil {
		for _, item := range s.AudioFrames {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Communication != nil {
		if err := s.Communication.Validate(); err != nil {
			return err
		}
	}
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	if s.Error != nil {
		if err := s.Error.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ChatResponseBodyAudioFrames struct {
	// The error code that may be provided when audio processing fails.
	//
	// example:
	//
	// DOWNSTREAM_ERROR
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The Base64-encoded data of the audio frame. The value for the final frame can be an empty string.
	//
	// example:
	//
	// SUQz
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
	// Specifies whether this is the last frame of the current audio stream.
	//
	// example:
	//
	// true
	Last *bool `json:"last,omitempty" xml:"last,omitempty"`
	// The error description returned based on the actual error when audio processing fails.
	//
	// example:
	//
	// Speech synthesis is temporarily unavailable
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The ID used to correlate audio errors with the current business request.
	//
	// example:
	//
	// req-example-001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The frame type. audio indicates an audio frame, and error indicates a processing failure.
	//
	// example:
	//
	// audio
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ChatResponseBodyAudioFrames) String() string {
	return dara.Prettify(s)
}

func (s ChatResponseBodyAudioFrames) GoString() string {
	return s.String()
}

func (s *ChatResponseBodyAudioFrames) GetCode() *string {
	return s.Code
}

func (s *ChatResponseBodyAudioFrames) GetData() *string {
	return s.Data
}

func (s *ChatResponseBodyAudioFrames) GetLast() *bool {
	return s.Last
}

func (s *ChatResponseBodyAudioFrames) GetMessage() *string {
	return s.Message
}

func (s *ChatResponseBodyAudioFrames) GetRequestId() *string {
	return s.RequestId
}

func (s *ChatResponseBodyAudioFrames) GetType() *string {
	return s.Type
}

func (s *ChatResponseBodyAudioFrames) SetCode(v string) *ChatResponseBodyAudioFrames {
	s.Code = &v
	return s
}

func (s *ChatResponseBodyAudioFrames) SetData(v string) *ChatResponseBodyAudioFrames {
	s.Data = &v
	return s
}

func (s *ChatResponseBodyAudioFrames) SetLast(v bool) *ChatResponseBodyAudioFrames {
	s.Last = &v
	return s
}

func (s *ChatResponseBodyAudioFrames) SetMessage(v string) *ChatResponseBodyAudioFrames {
	s.Message = &v
	return s
}

func (s *ChatResponseBodyAudioFrames) SetRequestId(v string) *ChatResponseBodyAudioFrames {
	s.RequestId = &v
	return s
}

func (s *ChatResponseBodyAudioFrames) SetType(v string) *ChatResponseBodyAudioFrames {
	s.Type = &v
	return s
}

func (s *ChatResponseBodyAudioFrames) Validate() error {
	return dara.Validate(s)
}

type ChatResponseBodyCommunication struct {
	// The ID of the business request to which the current response belongs. When returned, it is consistent with communication.requestId in the request.
	//
	// example:
	//
	// req-example-001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The optional integer that identifies the business response frame. It can be 0 for gateway multi-frame aggregation. It does not represent a sequence number that can sort all network frames, nor is it a session or request ID.
	//
	// example:
	//
	// 1
	ResponseId *int64 `json:"responseId,omitempty" xml:"responseId,omitempty"`
	// The ID of the customer session to which the current response belongs.
	//
	// example:
	//
	// session-example-001
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
}

func (s ChatResponseBodyCommunication) String() string {
	return dara.Prettify(s)
}

func (s ChatResponseBodyCommunication) GoString() string {
	return s.String()
}

func (s *ChatResponseBodyCommunication) GetRequestId() *string {
	return s.RequestId
}

func (s *ChatResponseBodyCommunication) GetResponseId() *int64 {
	return s.ResponseId
}

func (s *ChatResponseBodyCommunication) GetSessionId() *string {
	return s.SessionId
}

func (s *ChatResponseBodyCommunication) SetRequestId(v string) *ChatResponseBodyCommunication {
	s.RequestId = &v
	return s
}

func (s *ChatResponseBodyCommunication) SetResponseId(v int64) *ChatResponseBodyCommunication {
	s.ResponseId = &v
	return s
}

func (s *ChatResponseBodyCommunication) SetSessionId(v string) *ChatResponseBodyCommunication {
	s.SessionId = &v
	return s
}

func (s *ChatResponseBodyCommunication) Validate() error {
	return dara.Validate(s)
}

type ChatResponseBodyData struct {
	// The optional business debugging information, which can be omitted or null. It may contain intentLabel in supported joint debugging scenarios. Read the specific structure and return timing based on the actual response.
	//
	// example:
	//
	// {"intentLabel":"image_search"}
	Debug interface{} `json:"debug,omitempty" xml:"debug,omitempty"`
	// The optional extension information attached to the business response. inputResources is an array of processing results for the input resources in the current round. Elements may contain contentIndex, type, resourceId, url, and fileName. contentIndex is the zero-based index of the original message content array, and text blocks are also counted.
	ExtraInfo *ChatResponseBodyDataExtraInfo `json:"extraInfo,omitempty" xml:"extraInfo,omitempty" type:"Struct"`
	// The optional array that may contain multiple body, process, or card messages. The multi_load/iframe text is a cumulative snapshot, and the full text is not repeatedly concatenated for each frame. Do not always retrieve only messages[0].
	Messages []*ChatResponseBodyDataMessages `json:"messages,omitempty" xml:"messages,omitempty" type:"Repeated"`
}

func (s ChatResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ChatResponseBodyData) GoString() string {
	return s.String()
}

func (s *ChatResponseBodyData) GetDebug() interface{} {
	return s.Debug
}

func (s *ChatResponseBodyData) GetExtraInfo() *ChatResponseBodyDataExtraInfo {
	return s.ExtraInfo
}

func (s *ChatResponseBodyData) GetMessages() []*ChatResponseBodyDataMessages {
	return s.Messages
}

func (s *ChatResponseBodyData) SetDebug(v interface{}) *ChatResponseBodyData {
	s.Debug = v
	return s
}

func (s *ChatResponseBodyData) SetExtraInfo(v *ChatResponseBodyDataExtraInfo) *ChatResponseBodyData {
	s.ExtraInfo = v
	return s
}

func (s *ChatResponseBodyData) SetMessages(v []*ChatResponseBodyDataMessages) *ChatResponseBodyData {
	s.Messages = v
	return s
}

func (s *ChatResponseBodyData) Validate() error {
	if s.ExtraInfo != nil {
		if err := s.ExtraInfo.Validate(); err != nil {
			return err
		}
	}
	if s.Messages != nil {
		for _, item := range s.Messages {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ChatResponseBodyDataExtraInfo struct {
	// Returned only when the response provides the processing results of the input resources in the current round.
	InputResources []*ChatResponseBodyDataExtraInfoInputResources `json:"inputResources,omitempty" xml:"inputResources,omitempty" type:"Repeated"`
}

func (s ChatResponseBodyDataExtraInfo) String() string {
	return dara.Prettify(s)
}

func (s ChatResponseBodyDataExtraInfo) GoString() string {
	return s.String()
}

func (s *ChatResponseBodyDataExtraInfo) GetInputResources() []*ChatResponseBodyDataExtraInfoInputResources {
	return s.InputResources
}

func (s *ChatResponseBodyDataExtraInfo) SetInputResources(v []*ChatResponseBodyDataExtraInfoInputResources) *ChatResponseBodyDataExtraInfo {
	s.InputResources = v
	return s
}

func (s *ChatResponseBodyDataExtraInfo) Validate() error {
	if s.InputResources != nil {
		for _, item := range s.InputResources {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ChatResponseBodyDataExtraInfoInputResources struct {
	// The zero-based index, counted according to the original content array, including text blocks.
	//
	// example:
	//
	// 1
	ContentIndex *int32 `json:"contentIndex,omitempty" xml:"contentIndex,omitempty"`
	// Returned when a file name is available.
	//
	// example:
	//
	// cat.png
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	// The identifier of the input resource in the current round, used to associate the corresponding resource.
	//
	// example:
	//
	// ws_example_001
	ResourceId *string `json:"resourceId,omitempty" xml:"resourceId,omitempty"`
	// The resource type corresponding to the original content block.
	//
	// example:
	//
	// image
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The accessible URL of the input resource in the current round.
	//
	// example:
	//
	// https://cdn.example.com/uploads/cat.png
	Url *string `json:"url,omitempty" xml:"url,omitempty"`
}

func (s ChatResponseBodyDataExtraInfoInputResources) String() string {
	return dara.Prettify(s)
}

func (s ChatResponseBodyDataExtraInfoInputResources) GoString() string {
	return s.String()
}

func (s *ChatResponseBodyDataExtraInfoInputResources) GetContentIndex() *int32 {
	return s.ContentIndex
}

func (s *ChatResponseBodyDataExtraInfoInputResources) GetFileName() *string {
	return s.FileName
}

func (s *ChatResponseBodyDataExtraInfoInputResources) GetResourceId() *string {
	return s.ResourceId
}

func (s *ChatResponseBodyDataExtraInfoInputResources) GetType() *string {
	return s.Type
}

func (s *ChatResponseBodyDataExtraInfoInputResources) GetUrl() *string {
	return s.Url
}

func (s *ChatResponseBodyDataExtraInfoInputResources) SetContentIndex(v int32) *ChatResponseBodyDataExtraInfoInputResources {
	s.ContentIndex = &v
	return s
}

func (s *ChatResponseBodyDataExtraInfoInputResources) SetFileName(v string) *ChatResponseBodyDataExtraInfoInputResources {
	s.FileName = &v
	return s
}

func (s *ChatResponseBodyDataExtraInfoInputResources) SetResourceId(v string) *ChatResponseBodyDataExtraInfoInputResources {
	s.ResourceId = &v
	return s
}

func (s *ChatResponseBodyDataExtraInfoInputResources) SetType(v string) *ChatResponseBodyDataExtraInfoInputResources {
	s.Type = &v
	return s
}

func (s *ChatResponseBodyDataExtraInfoInputResources) SetUrl(v string) *ChatResponseBodyDataExtraInfoInputResources {
	s.Url = &v
	return s
}

func (s *ChatResponseBodyDataExtraInfoInputResources) Validate() error {
	return dara.Validate(s)
}

type ChatResponseBodyDataMessages struct {
	// The optional polymorphic content, parsed based on the mimeType. The multi_load/iframe content is typically a cumulative text snapshot, and subsequent frames update the current content. Process and card messages are handled according to their respective types. Do not force cast any content to a string.
	//
	// example:
	//
	// Images are as follows [(image_waterfall_1)]
	Content interface{} `json:"content,omitempty" xml:"content,omitempty"`
	// The optional and extensible message metadata. Body messages can provide cards through multiLoad. Process messages can include sourceSeq, type, barTitle, and content based on the type, which are used to associate and display the corresponding content.
	MetaData *ChatResponseBodyDataMessagesMetaData `json:"metaData,omitempty" xml:"metaData,omitempty" type:"Struct"`
	// The message type. Parse the body, progress, optional signals, and follow-up questions based on this value. For common types, refer to the integration guide.
	//
	// example:
	//
	// multi_load/iframe
	MimeType *string `json:"mimeType,omitempty" xml:"mimeType,omitempty"`
	// The optional message status, such as processing or complete. The complete status only ends the current message and does not replace the SSE event:complete. An HTTP 200 status code or a single message with the complete status is not sufficient to determine the success of the entire stream.
	//
	// example:
	//
	// complete
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ChatResponseBodyDataMessages) String() string {
	return dara.Prettify(s)
}

func (s ChatResponseBodyDataMessages) GoString() string {
	return s.String()
}

func (s *ChatResponseBodyDataMessages) GetContent() interface{} {
	return s.Content
}

func (s *ChatResponseBodyDataMessages) GetMetaData() *ChatResponseBodyDataMessagesMetaData {
	return s.MetaData
}

func (s *ChatResponseBodyDataMessages) GetMimeType() *string {
	return s.MimeType
}

func (s *ChatResponseBodyDataMessages) GetStatus() *string {
	return s.Status
}

func (s *ChatResponseBodyDataMessages) SetContent(v interface{}) *ChatResponseBodyDataMessages {
	s.Content = v
	return s
}

func (s *ChatResponseBodyDataMessages) SetMetaData(v *ChatResponseBodyDataMessagesMetaData) *ChatResponseBodyDataMessages {
	s.MetaData = v
	return s
}

func (s *ChatResponseBodyDataMessages) SetMimeType(v string) *ChatResponseBodyDataMessages {
	s.MimeType = &v
	return s
}

func (s *ChatResponseBodyDataMessages) SetStatus(v string) *ChatResponseBodyDataMessages {
	s.Status = &v
	return s
}

func (s *ChatResponseBodyDataMessages) Validate() error {
	if s.MetaData != nil {
		if err := s.MetaData.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ChatResponseBodyDataMessagesMetaData struct {
	// The context title used to display the current process. For the processing status, refer to the status of the corresponding message.
	//
	// example:
	//
	// Issue analysis
	BarTitle *string `json:"barTitle,omitempty" xml:"barTitle,omitempty"`
	// The data structure varies based on the module type. In bar/progress, the thinking process uses body, tools and completion prompts use title, and materials or images retrieved during the process use docs and images respectively. For complete keys and examples, refer to the integration guide.
	//
	// example:
	//
	// {"body":"Analyzing the issue","status":"processing"}
	Content interface{} `json:"content,omitempty" xml:"content,omitempty"`
	// The list of structured content associated with the body, such as image and text cards, returned based on the message type.
	MultiLoad []*ChatResponseBodyDataMessagesMetaDataMultiLoad `json:"multiLoad,omitempty" xml:"multiLoad,omitempty" type:"Repeated"`
	// Associates updates of the same module based on the current request and sourceSeq. A new complete snapshot replaces the old snapshot.
	//
	// example:
	//
	// thinking-1
	SourceSeq *string `json:"sourceSeq,omitempty" xml:"sourceSeq,omitempty"`
	// The process module type, such as bar_thinking, bar_tool, bar_think_finish, bar_ref_source_inline, or bar_image_inline. Select the display component based on the actual type.
	//
	// example:
	//
	// bar_thinking
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ChatResponseBodyDataMessagesMetaData) String() string {
	return dara.Prettify(s)
}

func (s ChatResponseBodyDataMessagesMetaData) GoString() string {
	return s.String()
}

func (s *ChatResponseBodyDataMessagesMetaData) GetBarTitle() *string {
	return s.BarTitle
}

func (s *ChatResponseBodyDataMessagesMetaData) GetContent() interface{} {
	return s.Content
}

func (s *ChatResponseBodyDataMessagesMetaData) GetMultiLoad() []*ChatResponseBodyDataMessagesMetaDataMultiLoad {
	return s.MultiLoad
}

func (s *ChatResponseBodyDataMessagesMetaData) GetSourceSeq() *string {
	return s.SourceSeq
}

func (s *ChatResponseBodyDataMessagesMetaData) GetType() *string {
	return s.Type
}

func (s *ChatResponseBodyDataMessagesMetaData) SetBarTitle(v string) *ChatResponseBodyDataMessagesMetaData {
	s.BarTitle = &v
	return s
}

func (s *ChatResponseBodyDataMessagesMetaData) SetContent(v interface{}) *ChatResponseBodyDataMessagesMetaData {
	s.Content = v
	return s
}

func (s *ChatResponseBodyDataMessagesMetaData) SetMultiLoad(v []*ChatResponseBodyDataMessagesMetaDataMultiLoad) *ChatResponseBodyDataMessagesMetaData {
	s.MultiLoad = v
	return s
}

func (s *ChatResponseBodyDataMessagesMetaData) SetSourceSeq(v string) *ChatResponseBodyDataMessagesMetaData {
	s.SourceSeq = &v
	return s
}

func (s *ChatResponseBodyDataMessagesMetaData) SetType(v string) *ChatResponseBodyDataMessagesMetaData {
	s.Type = &v
	return s
}

func (s *ChatResponseBodyDataMessagesMetaData) Validate() error {
	if s.MultiLoad != nil {
		for _, item := range s.MultiLoad {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ChatResponseBodyDataMessagesMetaDataMultiLoad struct {
	// The optional content, with a structure that varies based on the card type. Image and text cards may contain a list of resources.
	//
	// example:
	//
	// {"list":[{"imageUrl":"https://images.example.com/cat.png"}]}
	Content interface{} `json:"content,omitempty" xml:"content,omitempty"`
	// Associates with the card reference in the body. The same identifier represents the same card.
	//
	// example:
	//
	// image_waterfall_1
	SourceSeq *string `json:"sourceSeq,omitempty" xml:"sourceSeq,omitempty"`
	// Selects the card display component based on the type.
	//
	// example:
	//
	// image_waterfall
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ChatResponseBodyDataMessagesMetaDataMultiLoad) String() string {
	return dara.Prettify(s)
}

func (s ChatResponseBodyDataMessagesMetaDataMultiLoad) GoString() string {
	return s.String()
}

func (s *ChatResponseBodyDataMessagesMetaDataMultiLoad) GetContent() interface{} {
	return s.Content
}

func (s *ChatResponseBodyDataMessagesMetaDataMultiLoad) GetSourceSeq() *string {
	return s.SourceSeq
}

func (s *ChatResponseBodyDataMessagesMetaDataMultiLoad) GetType() *string {
	return s.Type
}

func (s *ChatResponseBodyDataMessagesMetaDataMultiLoad) SetContent(v interface{}) *ChatResponseBodyDataMessagesMetaDataMultiLoad {
	s.Content = v
	return s
}

func (s *ChatResponseBodyDataMessagesMetaDataMultiLoad) SetSourceSeq(v string) *ChatResponseBodyDataMessagesMetaDataMultiLoad {
	s.SourceSeq = &v
	return s
}

func (s *ChatResponseBodyDataMessagesMetaDataMultiLoad) SetType(v string) *ChatResponseBodyDataMessagesMetaDataMultiLoad {
	s.Type = &v
	return s
}

func (s *ChatResponseBodyDataMessagesMetaDataMultiLoad) Validate() error {
	return dara.Validate(s)
}

type ChatResponseBodyError struct {
	// The optional error code, which can be a string or a number, indicating the specific error type of the service or agent. Programs should make judgments based on the code and not rely on the full text of the message. A numeric business code of 500 does not necessarily mean that the HTTP status code is 500.
	//
	// example:
	//
	// INVALID_REQUEST
	Code interface{} `json:"code,omitempty" xml:"code,omitempty"`
	// The descriptive text of the business error.
	//
	// example:
	//
	// Invalid request parameters
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The business request correlation ID for failed calls, used for troubleshooting.
	//
	// example:
	//
	// req-example-001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ChatResponseBodyError) String() string {
	return dara.Prettify(s)
}

func (s ChatResponseBodyError) GoString() string {
	return s.String()
}

func (s *ChatResponseBodyError) GetCode() interface{} {
	return s.Code
}

func (s *ChatResponseBodyError) GetMessage() *string {
	return s.Message
}

func (s *ChatResponseBodyError) GetRequestId() *string {
	return s.RequestId
}

func (s *ChatResponseBodyError) SetCode(v interface{}) *ChatResponseBodyError {
	s.Code = v
	return s
}

func (s *ChatResponseBodyError) SetMessage(v string) *ChatResponseBodyError {
	s.Message = &v
	return s
}

func (s *ChatResponseBodyError) SetRequestId(v string) *ChatResponseBodyError {
	s.RequestId = &v
	return s
}

func (s *ChatResponseBodyError) Validate() error {
	return dara.Validate(s)
}
