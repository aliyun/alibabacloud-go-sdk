// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
	"io"
)

type iSearchImageByPicAdvanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCategoryId(v int32) *SearchImageByPicAdvanceRequest
	GetCategoryId() *int32
	SetCrop(v bool) *SearchImageByPicAdvanceRequest
	GetCrop() *bool
	SetDistinctProductId(v bool) *SearchImageByPicAdvanceRequest
	GetDistinctProductId() *bool
	SetFilter(v string) *SearchImageByPicAdvanceRequest
	GetFilter() *string
	SetInstanceName(v string) *SearchImageByPicAdvanceRequest
	GetInstanceName() *string
	SetNum(v int32) *SearchImageByPicAdvanceRequest
	GetNum() *int32
	SetPicContentObject(v io.Reader) *SearchImageByPicAdvanceRequest
	GetPicContentObject() io.Reader
	SetRegion(v string) *SearchImageByPicAdvanceRequest
	GetRegion() *string
	SetScoreThreshold(v string) *SearchImageByPicAdvanceRequest
	GetScoreThreshold() *string
	SetStart(v int32) *SearchImageByPicAdvanceRequest
	GetStart() *int32
}

type SearchImageByPicAdvanceRequest struct {
	// The product category. For more information, see [Category reference](https://help.aliyun.com/document_detail/179184.html).
	//
	//  - For product image search, if you specify a category, the specified category is used. If you do not specify a category, the system predicts the category. You can obtain the predicted category from the response.
	//
	// <props="china">
	//
	//  - For fabric, trademark, generic furniture and home, and industrial hardware image search, the system sets the category to 88888888 regardless of whether you specify a category.
	//
	// <props="intl">
	//
	//  - For generic image search, the system sets the category to 88888888 regardless of whether you specify a category.
	//
	// example:
	//
	// 88888888
	CategoryId *int32 `json:"CategoryId,omitempty" xml:"CategoryId,omitempty"`
	// Specifies whether to perform subject identification. Default value: true.
	//
	//  - If you set this parameter to true, the system performs subject identification and searches for images based on the identified subject. You can obtain the subject identification result from the response.
	//
	//  - If you set this parameter to false, the system does not perform subject identification and searches for images based on the entire image.
	//
	// <props="china">
	//
	// - For fabric image search, this parameter is ignored, and the system searches for images based on the entire image.
	//
	// example:
	//
	// true
	Crop *bool `json:"Crop,omitempty" xml:"Crop,omitempty"`
	// Specifies whether to deduplicate data based on the ProductId field during the search.
	//
	// example:
	//
	// false
	DistinctProductId *bool `json:"DistinctProductId,omitempty" xml:"DistinctProductId,omitempty"`
	// The filter condition. The int_attr field supports the following operators: in, not in, greater than (>), greater than or equal to (>=), less than (<), less than or equal to (<=), and equal to (=). The str_attr field supports the following operators: in, not in, equal to (=), and not equal to (!=). You can use AND and OR to connect multiple conditions.
	//
	// Examples:
	//
	// - int_attr >= 100
	//
	// - str_attr != "value1"
	//
	// - int_attr = 1000 AND str_attr = "value1"
	//
	// > The filter condition can be up to 4,096 characters in length.
	//
	// example:
	//
	// int_attr=1000 AND str_attr="value1"
	Filter *string `json:"Filter,omitempty" xml:"Filter,omitempty"`
	// The name of the Image Search instance. The name can be up to 20 characters in length.
	//
	// If you have purchased an Image Search instance, you can log on to the [Image Search console](https://imagesearch.console.aliyun.com/) to view the instance name.
	//
	// If you have not purchased an Image Search instance, refer to [Activate the service](https://help.aliyun.com/document_detail/179178.html) and [Create an instance](https://help.aliyun.com/document_detail/66569.html).
	//
	// > The instance name is different from the instance ID. Make sure to distinguish between them.
	//
	// This parameter is required.
	//
	// example:
	//
	// demoinstance1
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
	// The number of results to return. Valid values: 1 to 100. Default value: 10.
	//
	// example:
	//
	// 10
	Num *int32 `json:"Num,omitempty" xml:"Num,omitempty"`
	// The image content.
	//
	//  - The image size cannot exceed 4 MB.
	//
	//  - Supported image formats: PNG, JPG, JPEG, BMP, GIF, WEBP, TIFF, and PPM.
	//
	//  - The transmission timeout period cannot exceed 5 seconds.
	//
	// <props="china">
	//
	//  - If the service type is product image search, generic image search, furniture and home image search, or industrial hardware image search, the image width and height must be between 100 and 4,096 pixels.
	//
	// If the service type is trademark image search, the image width and height must be between 200 and 4,096 pixels.
	//
	// If the service type is fabric image search, the image width and height must be between 448 and 4,096 pixels.
	//
	// <props="intl">
	//
	//  - If the service type is product image search or generic image search, the image width and height must be between 100 and 4,096 pixels.
	//
	// - The image cannot contain rotation information.
	//
	// > - **Call the operation by using an SDK:**
	//
	//   - If you use the V3 SDK, you do not need to specify the PicContent parameter. The SDK encapsulates this parameter into the PicContentObject parameter and automatically converts it to Base64 encoding. For specific examples, refer to [Java SDK](https://help.aliyun.com/document_detail/179188.html).
	//
	//   - The SDK does not support passing an image URL directly. The V3 SDK provides an alternative method to upload an image by URL. For specific examples, refer to [Java SDK](https://help.aliyun.com/document_detail/179188.html).
	//
	// - **Call the operation by using the Alibaba Cloud OpenAPI portal:**
	//
	//   - If you use the **2019-03-25*	- version, enter the **Base64*	- encoding of the image in the **PicContent*	- parameter.
	//
	//   - If you use the **2020-12-14*	- version, click to upload the image directly in the **PicContent*	- parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// AAAANSUhEUgAAAPcAAAEVCAYAAAA8d3NuAAAAAXNSR0IArs......RK5CYII=
	PicContentObject io.Reader `json:"PicContent,omitempty" xml:"PicContent,omitempty"`
	// The subject area of the image. The format is `x1,x2,y1,y2`, where `x1,y1` represents the upper-left corner and `x2,y2` represents the lower-right corner.
	//
	// > - If you specify the Region parameter, the system searches for images based on the specified region regardless of the value of the Crop parameter.
	//
	// <props="china">
	//
	// - For fabric image search, this parameter is ignored, and the system searches for images based on the entire image.
	//
	// example:
	//
	// 280,486,232,351
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// The similarity score threshold. If you specify this parameter, only the information about images whose similarity scores are greater than or equal to the threshold is returned. Valid values: 0.00 to 1.00. The value can be accurate to two decimal places. Default value: 0.00.
	//
	// example:
	//
	// 0.50
	ScoreThreshold *string `json:"ScoreThreshold,omitempty" xml:"ScoreThreshold,omitempty"`
	// The starting position of the results to return. Valid values: 0 to 499. Default value: 0.
	//
	// example:
	//
	// 0
	Start *int32 `json:"Start,omitempty" xml:"Start,omitempty"`
}

func (s SearchImageByPicAdvanceRequest) String() string {
	return dara.Prettify(s)
}

func (s SearchImageByPicAdvanceRequest) GoString() string {
	return s.String()
}

func (s *SearchImageByPicAdvanceRequest) GetCategoryId() *int32 {
	return s.CategoryId
}

func (s *SearchImageByPicAdvanceRequest) GetCrop() *bool {
	return s.Crop
}

func (s *SearchImageByPicAdvanceRequest) GetDistinctProductId() *bool {
	return s.DistinctProductId
}

func (s *SearchImageByPicAdvanceRequest) GetFilter() *string {
	return s.Filter
}

func (s *SearchImageByPicAdvanceRequest) GetInstanceName() *string {
	return s.InstanceName
}

func (s *SearchImageByPicAdvanceRequest) GetNum() *int32 {
	return s.Num
}

func (s *SearchImageByPicAdvanceRequest) GetPicContentObject() io.Reader {
	return s.PicContentObject
}

func (s *SearchImageByPicAdvanceRequest) GetRegion() *string {
	return s.Region
}

func (s *SearchImageByPicAdvanceRequest) GetScoreThreshold() *string {
	return s.ScoreThreshold
}

func (s *SearchImageByPicAdvanceRequest) GetStart() *int32 {
	return s.Start
}

func (s *SearchImageByPicAdvanceRequest) SetCategoryId(v int32) *SearchImageByPicAdvanceRequest {
	s.CategoryId = &v
	return s
}

func (s *SearchImageByPicAdvanceRequest) SetCrop(v bool) *SearchImageByPicAdvanceRequest {
	s.Crop = &v
	return s
}

func (s *SearchImageByPicAdvanceRequest) SetDistinctProductId(v bool) *SearchImageByPicAdvanceRequest {
	s.DistinctProductId = &v
	return s
}

func (s *SearchImageByPicAdvanceRequest) SetFilter(v string) *SearchImageByPicAdvanceRequest {
	s.Filter = &v
	return s
}

func (s *SearchImageByPicAdvanceRequest) SetInstanceName(v string) *SearchImageByPicAdvanceRequest {
	s.InstanceName = &v
	return s
}

func (s *SearchImageByPicAdvanceRequest) SetNum(v int32) *SearchImageByPicAdvanceRequest {
	s.Num = &v
	return s
}

func (s *SearchImageByPicAdvanceRequest) SetPicContentObject(v io.Reader) *SearchImageByPicAdvanceRequest {
	s.PicContentObject = v
	return s
}

func (s *SearchImageByPicAdvanceRequest) SetRegion(v string) *SearchImageByPicAdvanceRequest {
	s.Region = &v
	return s
}

func (s *SearchImageByPicAdvanceRequest) SetScoreThreshold(v string) *SearchImageByPicAdvanceRequest {
	s.ScoreThreshold = &v
	return s
}

func (s *SearchImageByPicAdvanceRequest) SetStart(v int32) *SearchImageByPicAdvanceRequest {
	s.Start = &v
	return s
}

func (s *SearchImageByPicAdvanceRequest) Validate() error {
	return dara.Validate(s)
}
