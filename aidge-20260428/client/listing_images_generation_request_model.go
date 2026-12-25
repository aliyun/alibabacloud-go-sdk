// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListingImagesGenerationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFirstImageWhiteBackground(v bool) *ListingImagesGenerationRequest
	GetFirstImageWhiteBackground() *bool
	SetImageUrl(v []*string) *ListingImagesGenerationRequest
	GetImageUrl() []*string
	SetMode(v string) *ListingImagesGenerationRequest
	GetMode() *string
	SetProductDescription(v string) *ListingImagesGenerationRequest
	GetProductDescription() *string
	SetProductTitle(v string) *ListingImagesGenerationRequest
	GetProductTitle() *string
	SetRatio(v string) *ListingImagesGenerationRequest
	GetRatio() *string
	SetReferenceImageUrl(v []*string) *ListingImagesGenerationRequest
	GetReferenceImageUrl() []*string
	SetRequestedImageCount(v int32) *ListingImagesGenerationRequest
	GetRequestedImageCount() *int32
	SetResolution(v string) *ListingImagesGenerationRequest
	GetResolution() *string
	SetSuiteType(v string) *ListingImagesGenerationRequest
	GetSuiteType() *string
	SetTargetLanguage(v string) *ListingImagesGenerationRequest
	GetTargetLanguage() *string
}

type ListingImagesGenerationRequest struct {
	// Specifies whether the first image has a white background. This parameter takes effect only when the suite type is mainImage and no reference images are provided. If set to true, the first image is generated with a white background. If reference images are provided, this parameter does not take effect. Default value: false.
	//
	// example:
	//
	// false
	FirstImageWhiteBackground *bool `json:"FirstImageWhiteBackground,omitempty" xml:"FirstImageWhiteBackground,omitempty"`
	// The product image URLs. Supports multiple specifications or angles for the same product. The lite mode supports up to 2 images, and the plus mode supports up to 5 images. We recommend using white-background images. The URLs must be publicly accessible over HTTP or HTTPS. Supported formats: JPG, JPEG, PNG, BMP, and WEBP. Resolution: 256 to 2,049 pixels per side. Maximum file size: 10 MB.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["https://example.com/product.png"]
	ImageUrl []*string `json:"ImageUrl,omitempty" xml:"ImageUrl,omitempty" type:"Repeated"`
	// The generation mode. Valid values:
	//
	// - plus: The only supported value.
	//
	// This parameter is required.
	//
	// example:
	//
	// lite
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The product description. The length is 1 to 2,000 characters. It can include materials, specifications, usage, and actual selling points, which are used to generate the suite content.
	//
	// example:
	//
	// Ergonomic office chair with adjustable lumbar support
	ProductDescription *string `json:"ProductDescription,omitempty" xml:"ProductDescription,omitempty"`
	// The product title. The length is 1 to 200 characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// Ergonomic Office Chair
	ProductTitle *string `json:"ProductTitle,omitempty" xml:"ProductTitle,omitempty"`
	// The aspect ratio. Valid values: 1:1, 2:3, 3:2, 3:4, 4:3, 9:16, and 16:9. This parameter takes effect only for main images and detail images. Both A+ types use fixed sizes, so this parameter does not take effect for A+ images. Default value: 1:1.
	//
	// example:
	//
	// 1:1
	Ratio *string `json:"Ratio,omitempty" xml:"Ratio,omitempty"`
	// The layout reference images for each page. If specified, the number of images must equal RequestedImageCount, and the images correspond to each page in array order. Currently, this parameter references the structural layout, while the overall style is provided by separate style text. Upload as many images as you need to generate. Maximum number of images: 8.
	//
	// example:
	//
	// ["https://example.com/reference.png"]
	ReferenceImageUrl []*string `json:"ReferenceImageUrl,omitempty" xml:"ReferenceImageUrl,omitempty" type:"Repeated"`
	// The number of images to generate. When no reference images are provided, the valid values are integers from 4 to 8. Default value: 6.
	//
	// example:
	//
	// 6
	RequestedImageCount *int32 `json:"RequestedImageCount,omitempty" xml:"RequestedImageCount,omitempty"`
	// The resolution. Valid values:
	//
	// - 1K: 1K resolution.
	//
	// - 2K: 2K resolution.
	//
	// This parameter is required for non-A+ suites. It does not take effect when SuiteType is set to aplus or aplusProWeb.
	//
	// example:
	//
	// 1K
	Resolution *string `json:"Resolution,omitempty" xml:"Resolution,omitempty"`
	// The suite image type. Valid values:
	//
	// - mainImage: Main image.
	//
	// - detailImage: Detail image.
	//
	// - aplus: Standard A+ image.
	//
	// - aplusProWeb: Premium A+ image for web.
	//
	// This parameter is required.
	//
	// example:
	//
	// mainImage
	SuiteType *string `json:"SuiteType,omitempty" xml:"SuiteType,omitempty"`
	// The target language code. Valid values:
	//
	// - zh: Chinese.
	//
	// - en: English.
	//
	// - de: German.
	//
	// - fr: French.
	//
	// - ru: Russian.
	//
	// - it: Italian.
	//
	// - es: Spanish.
	//
	// - ko: Korean.
	//
	// - th: Thai.
	//
	// - pt: Portuguese.
	//
	// - ms: Malay.
	//
	// - nl: Dutch.
	//
	// - pl: Polish.
	//
	// - sv: Swedish.
	//
	// - tr: Turkish.
	//
	// - ja: Japanese.
	//
	// This parameter is required.
	//
	// example:
	//
	// en
	TargetLanguage *string `json:"TargetLanguage,omitempty" xml:"TargetLanguage,omitempty"`
}

func (s ListingImagesGenerationRequest) String() string {
	return dara.Prettify(s)
}

func (s ListingImagesGenerationRequest) GoString() string {
	return s.String()
}

func (s *ListingImagesGenerationRequest) GetFirstImageWhiteBackground() *bool {
	return s.FirstImageWhiteBackground
}

func (s *ListingImagesGenerationRequest) GetImageUrl() []*string {
	return s.ImageUrl
}

func (s *ListingImagesGenerationRequest) GetMode() *string {
	return s.Mode
}

func (s *ListingImagesGenerationRequest) GetProductDescription() *string {
	return s.ProductDescription
}

func (s *ListingImagesGenerationRequest) GetProductTitle() *string {
	return s.ProductTitle
}

func (s *ListingImagesGenerationRequest) GetRatio() *string {
	return s.Ratio
}

func (s *ListingImagesGenerationRequest) GetReferenceImageUrl() []*string {
	return s.ReferenceImageUrl
}

func (s *ListingImagesGenerationRequest) GetRequestedImageCount() *int32 {
	return s.RequestedImageCount
}

func (s *ListingImagesGenerationRequest) GetResolution() *string {
	return s.Resolution
}

func (s *ListingImagesGenerationRequest) GetSuiteType() *string {
	return s.SuiteType
}

func (s *ListingImagesGenerationRequest) GetTargetLanguage() *string {
	return s.TargetLanguage
}

func (s *ListingImagesGenerationRequest) SetFirstImageWhiteBackground(v bool) *ListingImagesGenerationRequest {
	s.FirstImageWhiteBackground = &v
	return s
}

func (s *ListingImagesGenerationRequest) SetImageUrl(v []*string) *ListingImagesGenerationRequest {
	s.ImageUrl = v
	return s
}

func (s *ListingImagesGenerationRequest) SetMode(v string) *ListingImagesGenerationRequest {
	s.Mode = &v
	return s
}

func (s *ListingImagesGenerationRequest) SetProductDescription(v string) *ListingImagesGenerationRequest {
	s.ProductDescription = &v
	return s
}

func (s *ListingImagesGenerationRequest) SetProductTitle(v string) *ListingImagesGenerationRequest {
	s.ProductTitle = &v
	return s
}

func (s *ListingImagesGenerationRequest) SetRatio(v string) *ListingImagesGenerationRequest {
	s.Ratio = &v
	return s
}

func (s *ListingImagesGenerationRequest) SetReferenceImageUrl(v []*string) *ListingImagesGenerationRequest {
	s.ReferenceImageUrl = v
	return s
}

func (s *ListingImagesGenerationRequest) SetRequestedImageCount(v int32) *ListingImagesGenerationRequest {
	s.RequestedImageCount = &v
	return s
}

func (s *ListingImagesGenerationRequest) SetResolution(v string) *ListingImagesGenerationRequest {
	s.Resolution = &v
	return s
}

func (s *ListingImagesGenerationRequest) SetSuiteType(v string) *ListingImagesGenerationRequest {
	s.SuiteType = &v
	return s
}

func (s *ListingImagesGenerationRequest) SetTargetLanguage(v string) *ListingImagesGenerationRequest {
	s.TargetLanguage = &v
	return s
}

func (s *ListingImagesGenerationRequest) Validate() error {
	return dara.Validate(s)
}
