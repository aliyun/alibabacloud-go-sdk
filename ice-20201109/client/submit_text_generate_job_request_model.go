// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitTextGenerateJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *SubmitTextGenerateJobRequest
	GetDescription() *string
	SetGenerateConfig(v string) *SubmitTextGenerateJobRequest
	GetGenerateConfig() *string
	SetTitle(v string) *SubmitTextGenerateJobRequest
	GetTitle() *string
	SetType(v string) *SubmitTextGenerateJobRequest
	GetType() *string
	SetUserData(v string) *SubmitTextGenerateJobRequest
	GetUserData() *string
}

type SubmitTextGenerateJobRequest struct {
	// The description of the task. The description can be up to 1,024 bytes in length and must be encoded in UTF-8.
	//
	// example:
	//
	// Test Description
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The generation configuration. When Type is set to Title or MarketingCopy, you must specify the following fields:
	//
	// - keywords: the keywords used to generate the title or marketing copy. Required.
	//
	// - textLength: the word count of the generated copy. Valid values: 5 to 1000. The actual word count of the generated copy may be slightly less than or equal to this value, but will not exceed it. Required.
	//
	// - targetCount: the number of copies to generate. Valid values: 1 to 1000. Required.
	//
	// When Type is set to StoryboardScript, you must specify the following field:
	//
	// - originText: the original copy used to generate the storyboard script. Required.
	//
	// example:
	//
	// {"keywords":"New store cake,Animal cream","textLength":100,"targetCount":3} or {"originText": "A new cake shop has opened on the street,Selling cream cakes,Fruit cake,Bread,Muffins, etc..A coffee shop has opened across from the cake shop,An endless stream of customers."}
	GenerateConfig *string `json:"GenerateConfig,omitempty" xml:"GenerateConfig,omitempty"`
	// The title of the task.
	//
	// - The length cannot exceed 128 bytes.
	//
	// - The title must be encoded in UTF-8.
	//
	// example:
	//
	// Test Title
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
	// The type of the task. Valid values:
	//
	// - MarketingCopy: marketing copy
	//
	// - Title: short video title
	//
	// - StoryboardScript: storyboard script generated from copy
	//
	// example:
	//
	// MarketingCopy
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The custom settings in JSON format. The length cannot exceed 512 bytes. [Custom callback URL configuration](https://help.aliyun.com/document_detail/451631.html) is supported.
	//
	// example:
	//
	// {"NotifyAddress":"http://xx.xx.xxx"}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s SubmitTextGenerateJobRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitTextGenerateJobRequest) GoString() string {
	return s.String()
}

func (s *SubmitTextGenerateJobRequest) GetDescription() *string {
	return s.Description
}

func (s *SubmitTextGenerateJobRequest) GetGenerateConfig() *string {
	return s.GenerateConfig
}

func (s *SubmitTextGenerateJobRequest) GetTitle() *string {
	return s.Title
}

func (s *SubmitTextGenerateJobRequest) GetType() *string {
	return s.Type
}

func (s *SubmitTextGenerateJobRequest) GetUserData() *string {
	return s.UserData
}

func (s *SubmitTextGenerateJobRequest) SetDescription(v string) *SubmitTextGenerateJobRequest {
	s.Description = &v
	return s
}

func (s *SubmitTextGenerateJobRequest) SetGenerateConfig(v string) *SubmitTextGenerateJobRequest {
	s.GenerateConfig = &v
	return s
}

func (s *SubmitTextGenerateJobRequest) SetTitle(v string) *SubmitTextGenerateJobRequest {
	s.Title = &v
	return s
}

func (s *SubmitTextGenerateJobRequest) SetType(v string) *SubmitTextGenerateJobRequest {
	s.Type = &v
	return s
}

func (s *SubmitTextGenerateJobRequest) SetUserData(v string) *SubmitTextGenerateJobRequest {
	s.UserData = &v
	return s
}

func (s *SubmitTextGenerateJobRequest) Validate() error {
	return dara.Validate(s)
}
