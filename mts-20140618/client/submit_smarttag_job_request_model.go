// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitSmarttagJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetContent(v string) *SubmitSmarttagJobRequest
	GetContent() *string
	SetContentAddr(v string) *SubmitSmarttagJobRequest
	GetContentAddr() *string
	SetContentType(v string) *SubmitSmarttagJobRequest
	GetContentType() *string
	SetInput(v string) *SubmitSmarttagJobRequest
	GetInput() *string
	SetNotifyUrl(v string) *SubmitSmarttagJobRequest
	GetNotifyUrl() *string
	SetOwnerAccount(v string) *SubmitSmarttagJobRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *SubmitSmarttagJobRequest
	GetOwnerId() *int64
	SetParams(v string) *SubmitSmarttagJobRequest
	GetParams() *string
	SetPipelineId(v string) *SubmitSmarttagJobRequest
	GetPipelineId() *string
	SetPriority(v string) *SubmitSmarttagJobRequest
	GetPriority() *string
	SetResourceOwnerAccount(v string) *SubmitSmarttagJobRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *SubmitSmarttagJobRequest
	GetResourceOwnerId() *int64
	SetTemplateId(v string) *SubmitSmarttagJobRequest
	GetTemplateId() *string
	SetTitle(v string) *SubmitSmarttagJobRequest
	GetTitle() *string
	SetUserData(v string) *SubmitSmarttagJobRequest
	GetUserData() *string
}

type SubmitSmarttagJobRequest struct {
	// The description of the video content. The description supports Chinese characters, English letters, digits, and hyphens (-). It cannot start with a special character and cannot exceed 1 KB in length.
	//
	// example:
	//
	// example content ****
	Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
	// **[Deprecated]**
	//
	// example:
	//
	// http://exampleBucket.oss-cn-shanghai.aliyuncs.com/mps-test/ai-tag.mp4
	ContentAddr *string `json:"ContentAddr,omitempty" xml:"ContentAddr,omitempty"`
	// **[Deprecated]**
	//
	// example:
	//
	// application/zip
	ContentType *string `json:"ContentType,omitempty" xml:"ContentType,omitempty"`
	Input       *string `json:"Input,omitempty" xml:"Input,omitempty"`
	// The callback URL. Only HTTP and HTTPS URLs are supported.
	//
	// example:
	//
	// https://example.com/endpoint/aliyun/ai?id=76401125000***
	NotifyUrl    *string `json:"NotifyUrl,omitempty" xml:"NotifyUrl,omitempty"`
	OwnerAccount *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId      *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The additional request parameters, which are represented as a JSON string. Example: `{"needAsrData":true, "needOcrData":false}`. Field descriptions:
	//
	// - needAsrData: a Boolean value that specifies whether to include the original automatic speech recognition (ASR) result in the analysis result. Default value: false. Valid values: true.
	//
	// - needOcrData: a Boolean value that specifies whether to include the original optical character recognition (OCR) result in the analysis result. Default value: false. Valid values: true.
	//
	// - needMetaData: a Boolean value that specifies whether to include metadata in the analysis result. Default value: false. Valid values: true.
	//
	// - nlpParams: a JSON object that specifies the input parameters of the natural language processing (NLP) operator. Default value: empty (the NLP operator is not used). For more information, see the supplementary description of request parameters.
	//
	// example:
	//
	// {"needAsrData":true, "needOcrData":false, "nlpParams":{"sourceLanguage":"cn"}}
	Params *string `json:"Params,omitempty" xml:"Params,omitempty"`
	// The ID of the MPS queue, which is used to differentiate business scenarios and bind message notifications. You can obtain the ID by choosing **MPS Console*	- > **Global Settings*	- > **MPS Queues**. You can leave this parameter empty or set it to a space to use the default MPS queue. The default concurrency of the default MPS queue is 10. To increase the concurrency, submit a [ticket](https://ia.aliyun.com/home?channel=ticket&mark=console-home).
	//
	//  > MPS queues can only be created in the background. For related query and update operations, see [Update an MPS queue](https://help.aliyun.com/document_detail/188374.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// 2
	PipelineId *string `json:"PipelineId,omitempty" xml:"PipelineId,omitempty"`
	// The priority of the job in its corresponding MPS queue. Valid values: 0 to 9. A value of 0 indicates the highest priority, and a value of 9 indicates the lowest priority. Default value: 5.
	//
	// example:
	//
	// 5
	Priority             *string `json:"Priority,omitempty" xml:"Priority,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The ID of the template, which is used to specify the analysis algorithm. Related operations: see [Add a template](https://help.aliyun.com/document_detail/602910.html), [Query templates](https://help.aliyun.com/document_detail/187770.html), [Update a template](https://help.aliyun.com/document_detail/187776.html), and [Delete a template](https://help.aliyun.com/document_detail/187775.html).
	//
	// You can also use public templates:
	//
	// - NLP analysis: public-nlp
	//
	// example:
	//
	// 39f8e0bc005e4f309379701645f4****
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
	// The title of the video. The title supports Chinese characters, English letters, digits, and hyphens (-). It cannot start with a special character and cannot exceed 256 bytes in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// example-title-****
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
	// The custom data that is passed through in the callback notification. The data cannot exceed 1 KB in length.
	//
	// example:
	//
	// {"key":"value"}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s SubmitSmarttagJobRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitSmarttagJobRequest) GoString() string {
	return s.String()
}

func (s *SubmitSmarttagJobRequest) GetContent() *string {
	return s.Content
}

func (s *SubmitSmarttagJobRequest) GetContentAddr() *string {
	return s.ContentAddr
}

func (s *SubmitSmarttagJobRequest) GetContentType() *string {
	return s.ContentType
}

func (s *SubmitSmarttagJobRequest) GetInput() *string {
	return s.Input
}

func (s *SubmitSmarttagJobRequest) GetNotifyUrl() *string {
	return s.NotifyUrl
}

func (s *SubmitSmarttagJobRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *SubmitSmarttagJobRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *SubmitSmarttagJobRequest) GetParams() *string {
	return s.Params
}

func (s *SubmitSmarttagJobRequest) GetPipelineId() *string {
	return s.PipelineId
}

func (s *SubmitSmarttagJobRequest) GetPriority() *string {
	return s.Priority
}

func (s *SubmitSmarttagJobRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *SubmitSmarttagJobRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *SubmitSmarttagJobRequest) GetTemplateId() *string {
	return s.TemplateId
}

func (s *SubmitSmarttagJobRequest) GetTitle() *string {
	return s.Title
}

func (s *SubmitSmarttagJobRequest) GetUserData() *string {
	return s.UserData
}

func (s *SubmitSmarttagJobRequest) SetContent(v string) *SubmitSmarttagJobRequest {
	s.Content = &v
	return s
}

func (s *SubmitSmarttagJobRequest) SetContentAddr(v string) *SubmitSmarttagJobRequest {
	s.ContentAddr = &v
	return s
}

func (s *SubmitSmarttagJobRequest) SetContentType(v string) *SubmitSmarttagJobRequest {
	s.ContentType = &v
	return s
}

func (s *SubmitSmarttagJobRequest) SetInput(v string) *SubmitSmarttagJobRequest {
	s.Input = &v
	return s
}

func (s *SubmitSmarttagJobRequest) SetNotifyUrl(v string) *SubmitSmarttagJobRequest {
	s.NotifyUrl = &v
	return s
}

func (s *SubmitSmarttagJobRequest) SetOwnerAccount(v string) *SubmitSmarttagJobRequest {
	s.OwnerAccount = &v
	return s
}

func (s *SubmitSmarttagJobRequest) SetOwnerId(v int64) *SubmitSmarttagJobRequest {
	s.OwnerId = &v
	return s
}

func (s *SubmitSmarttagJobRequest) SetParams(v string) *SubmitSmarttagJobRequest {
	s.Params = &v
	return s
}

func (s *SubmitSmarttagJobRequest) SetPipelineId(v string) *SubmitSmarttagJobRequest {
	s.PipelineId = &v
	return s
}

func (s *SubmitSmarttagJobRequest) SetPriority(v string) *SubmitSmarttagJobRequest {
	s.Priority = &v
	return s
}

func (s *SubmitSmarttagJobRequest) SetResourceOwnerAccount(v string) *SubmitSmarttagJobRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *SubmitSmarttagJobRequest) SetResourceOwnerId(v int64) *SubmitSmarttagJobRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *SubmitSmarttagJobRequest) SetTemplateId(v string) *SubmitSmarttagJobRequest {
	s.TemplateId = &v
	return s
}

func (s *SubmitSmarttagJobRequest) SetTitle(v string) *SubmitSmarttagJobRequest {
	s.Title = &v
	return s
}

func (s *SubmitSmarttagJobRequest) SetUserData(v string) *SubmitSmarttagJobRequest {
	s.UserData = &v
	return s
}

func (s *SubmitSmarttagJobRequest) Validate() error {
	return dara.Validate(s)
}
