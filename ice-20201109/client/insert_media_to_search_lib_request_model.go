// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInsertMediaToSearchLibRequest interface {
	dara.Model
	String() string
	GoString() string
	SetImagesInput(v string) *InsertMediaToSearchLibRequest
	GetImagesInput() *string
	SetInput(v string) *InsertMediaToSearchLibRequest
	GetInput() *string
	SetMediaId(v string) *InsertMediaToSearchLibRequest
	GetMediaId() *string
	SetMediaType(v string) *InsertMediaToSearchLibRequest
	GetMediaType() *string
	SetMsgBody(v string) *InsertMediaToSearchLibRequest
	GetMsgBody() *string
	SetNamespace(v string) *InsertMediaToSearchLibRequest
	GetNamespace() *string
	SetSearchLibName(v string) *InsertMediaToSearchLibRequest
	GetSearchLibName() *string
}

type InsertMediaToSearchLibRequest struct {
	// The information about the image set. This parameter is supported only in IP camera scenarios. The MediaType parameter must be set to video.
	//
	// example:
	//
	// {
	//
	//     "images": [
	//
	//         "oss://[example-bucket-]/[object_path-]xxx1.jpg",
	//
	//         "oss://[example-bucket-]/[object_path-]xxx2.jpg",
	//
	//         "oss://[example-bucket-]/[object_path-]xxx3.jpg",
	//
	//         "oss://[example-bucket-]/[object_path-]xxx4.jpg"
	//
	//     ]
	//
	// }
	ImagesInput *string `json:"ImagesInput,omitempty" xml:"ImagesInput,omitempty"`
	// The URL of the video, audio, or image file to be added to the library. Do not use temporary URLs, and ensure that the source file is accessible.
	//
	// > Ensure that the file name is correct and the bucket is in the same region where the API is called. Otherwise, the file may not be found or the API call may fail.
	//
	// > - OSS URL (recommended): oss://[bucket name]/[file path], such as oss://[example-bucket-****]/[object_path-****].
	//
	// > - HTTP URL: a publicly downloadable URL, such as http://example-test-****.mp4.
	//
	// This parameter is required.
	//
	// example:
	//
	// oss://[example-bucket-]/[object_path-]
	Input *string `json:"Input,omitempty" xml:"Input,omitempty"`
	// The ID of the media asset. The ID must be unique. If you do not specify this parameter, the system automatically generates an ID.
	//
	// example:
	//
	// 411bed50018971edb60b0764a0ec6***
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// The type of the media asset. Default value: video. Valid values:
	//
	// - video: Video.
	//
	// - image: Image.
	//
	// - audio: Audio.
	//
	// example:
	//
	// video
	MediaType *string `json:"MediaType,omitempty" xml:"MediaType,omitempty"`
	// The information about the media asset. The value is a JSON string. Supported fields:
	//
	// - title: the title, of the String type.
	//
	// - customFields: the custom fields, of the JSONObject type. This parameter cannot be modified. Supported sub-fields include intField1 of the Integer type, and strField1 and strField2 of the String type.
	//
	// example:
	//
	// {"title":"test","customFields":{"intField1":12,"strField1":"abc"}}
	MsgBody *string `json:"MsgBody,omitempty" xml:"MsgBody,omitempty"`
	// The namespace.
	//
	// example:
	//
	// name-1
	Namespace *string `json:"Namespace,omitempty" xml:"Namespace,omitempty"`
	// The name of the search library. You must call the CreateSearchLib operation to create the search library in advance.
	//
	// example:
	//
	// test1
	SearchLibName *string `json:"SearchLibName,omitempty" xml:"SearchLibName,omitempty"`
}

func (s InsertMediaToSearchLibRequest) String() string {
	return dara.Prettify(s)
}

func (s InsertMediaToSearchLibRequest) GoString() string {
	return s.String()
}

func (s *InsertMediaToSearchLibRequest) GetImagesInput() *string {
	return s.ImagesInput
}

func (s *InsertMediaToSearchLibRequest) GetInput() *string {
	return s.Input
}

func (s *InsertMediaToSearchLibRequest) GetMediaId() *string {
	return s.MediaId
}

func (s *InsertMediaToSearchLibRequest) GetMediaType() *string {
	return s.MediaType
}

func (s *InsertMediaToSearchLibRequest) GetMsgBody() *string {
	return s.MsgBody
}

func (s *InsertMediaToSearchLibRequest) GetNamespace() *string {
	return s.Namespace
}

func (s *InsertMediaToSearchLibRequest) GetSearchLibName() *string {
	return s.SearchLibName
}

func (s *InsertMediaToSearchLibRequest) SetImagesInput(v string) *InsertMediaToSearchLibRequest {
	s.ImagesInput = &v
	return s
}

func (s *InsertMediaToSearchLibRequest) SetInput(v string) *InsertMediaToSearchLibRequest {
	s.Input = &v
	return s
}

func (s *InsertMediaToSearchLibRequest) SetMediaId(v string) *InsertMediaToSearchLibRequest {
	s.MediaId = &v
	return s
}

func (s *InsertMediaToSearchLibRequest) SetMediaType(v string) *InsertMediaToSearchLibRequest {
	s.MediaType = &v
	return s
}

func (s *InsertMediaToSearchLibRequest) SetMsgBody(v string) *InsertMediaToSearchLibRequest {
	s.MsgBody = &v
	return s
}

func (s *InsertMediaToSearchLibRequest) SetNamespace(v string) *InsertMediaToSearchLibRequest {
	s.Namespace = &v
	return s
}

func (s *InsertMediaToSearchLibRequest) SetSearchLibName(v string) *InsertMediaToSearchLibRequest {
	s.SearchLibName = &v
	return s
}

func (s *InsertMediaToSearchLibRequest) Validate() error {
	return dara.Validate(s)
}
