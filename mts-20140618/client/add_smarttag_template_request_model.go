// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddSmarttagTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAnalyseTypes(v string) *AddSmarttagTemplateRequest
	GetAnalyseTypes() *string
	SetFaceCategoryIds(v string) *AddSmarttagTemplateRequest
	GetFaceCategoryIds() *string
	SetFaceCustomParamsConfig(v string) *AddSmarttagTemplateRequest
	GetFaceCustomParamsConfig() *string
	SetIndustry(v string) *AddSmarttagTemplateRequest
	GetIndustry() *string
	SetIsDefault(v bool) *AddSmarttagTemplateRequest
	GetIsDefault() *bool
	SetKeywordConfig(v string) *AddSmarttagTemplateRequest
	GetKeywordConfig() *string
	SetKnowledgeConfig(v string) *AddSmarttagTemplateRequest
	GetKnowledgeConfig() *string
	SetLabelCustomCategoryIds(v string) *AddSmarttagTemplateRequest
	GetLabelCustomCategoryIds() *string
	SetLabelCustomParamsConfig(v string) *AddSmarttagTemplateRequest
	GetLabelCustomParamsConfig() *string
	SetLabelType(v string) *AddSmarttagTemplateRequest
	GetLabelType() *string
	SetLabelVersion(v string) *AddSmarttagTemplateRequest
	GetLabelVersion() *string
	SetLandmarkGroupIds(v string) *AddSmarttagTemplateRequest
	GetLandmarkGroupIds() *string
	SetObjectGroupIds(v string) *AddSmarttagTemplateRequest
	GetObjectGroupIds() *string
	SetOwnerAccount(v string) *AddSmarttagTemplateRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *AddSmarttagTemplateRequest
	GetOwnerId() *int64
	SetResourceOwnerAccount(v string) *AddSmarttagTemplateRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *AddSmarttagTemplateRequest
	GetResourceOwnerId() *int64
	SetScene(v string) *AddSmarttagTemplateRequest
	GetScene() *string
	SetTemplateConfig(v string) *AddSmarttagTemplateRequest
	GetTemplateConfig() *string
	SetTemplateName(v string) *AddSmarttagTemplateRequest
	GetTemplateName() *string
}

type AddSmarttagTemplateRequest struct {
	// The analysis types. You can select multiple types and separate them with commas (,). The following types are supported:
	//
	// > Make sure that the file to be analyzed contains the results of the selected analysis types. Otherwise, the query result may be empty. For example, if you select ocr as the analysis type but the uploaded image does not contain OCR results, an empty result is returned.
	//
	// - **ocr**: recognizes labels from text in images.
	//
	// - **asr**: recognizes labels from audio speech.
	//
	// - **classification**: video categorization.
	//
	// - **shows**: recognizes TV shows in videos.
	//
	// - **face**: recognizes faces in videos or images.
	//
	// - **role**: recognizes character roles in videos.
	//
	// - **object**: recognizes objects in videos.
	//
	// - **tvstation**: recognizes TV station logos in videos.
	//
	// - **action**: recognizes action events in videos.
	//
	// - **emotion**: recognizes facial expressions in videos.
	//
	// - **landmark**: recognizes landmarks in videos.
	//
	// - **scene**: recognizes scenarios in videos.
	//
	// - **movieIp**: recognizes movie IPs in videos. This type is currently supported only in the China (Beijing) region.
	//
	// - **subtitle**: caption fetch feature.
	//
	// The mapping between analysis types and billable items is as follows:
	//
	// > Fees are generated for the analysis types enabled by configuring the smart tagging feature through this operation. For billing standards, see [Billable items](https://help.aliyun.com/document_detail/299952.html).
	//
	// - Video categorization and structured labels: All analysis types except face, ocr, and asr belong to this billable item. Fees are not accumulated.
	//
	// - Video face recognition: enabled when face is selected.
	//
	// - Video text recognition labels: enabled when ocr is selected.
	//
	// - Video speech recognition labels: enabled when asr is selected.
	//
	// This parameter is required.
	//
	// example:
	//
	// ocr
	AnalyseTypes *string `json:"AnalyseTypes,omitempty" xml:"AnalyseTypes,omitempty"`
	// The IDs of the face libraries used for recognition. You can select multiple IDs and separate them with commas (,). You can specify system face library IDs and custom face library IDs. The system face library IDs are as follows:
	//
	// - **celebrity**: celebrities.
	//
	// - **politician**: political figures.
	//
	// - **sensitive**: sensitive figures.
	//
	// For custom face library IDs, see [Register custom faces](https://help.aliyun.com/document_detail/187777.html).
	//
	// example:
	//
	// celebrity
	FaceCategoryIds *string `json:"FaceCategoryIds,omitempty" xml:"FaceCategoryIds,omitempty"`
	// The parameters of the face algorithm in JSON string format. Currently, you can adjust the face detection threshold and face recognition threshold.
	//
	// - **faceDetThreshold**: the face detection threshold. The default value is 0.999. This parameter takes effect only for unknown face analysis.
	//
	// - **faceRegThreshold**: the face recognition threshold. The default value is 0.9.
	//
	// example:
	//
	// { "faceDetThreshold":0.999, "faceRegThreshold":0.9 }
	FaceCustomParamsConfig *string `json:"FaceCustomParamsConfig,omitempty" xml:"FaceCustomParamsConfig,omitempty"`
	// The industry of the file to be analyzed. Default value: **common*	- (general industry). Select an appropriate industry so that the system can match the algorithm combinations suitable for the industry in the background. Valid values:
	//
	// - **microVideo**: short video industry.
	//
	// - **common**: general industry.
	//
	// This parameter is required.
	//
	// example:
	//
	// common
	Industry *string `json:"Industry,omitempty" xml:"Industry,omitempty"`
	// Specifies whether to set the template as the default template. If the template is set as the default template and no transcoding template is specified during transcoding, the default template is used. Valid values: **true*	- and **false**. Default value: **false**. An Alibaba Cloud account can have only one default template. An error is reported if you set multiple default templates.
	//
	// example:
	//
	// true
	IsDefault *bool `json:"IsDefault,omitempty" xml:"IsDefault,omitempty"`
	// The keyword tag configuration. The **type*	- field specifies the part-of-speech categories. You can select multiple categories and separate them with commas (,). The following categories are supported:
	//
	// - **name**: person name.
	//
	// - **location**: location name.
	//
	// - **organization**: organization name.
	//
	// - **other**: other.
	//
	// > If KeywordConfig is not passed, the Keyword field is invalid (not a JSON string), KeywordsConfig does not contain the type field, or the type field is invalid, keywords of all types are returned by default.
	//
	// example:
	//
	// "type": "name,location,organization,other" }
	KeywordConfig *string `json:"KeywordConfig,omitempty" xml:"KeywordConfig,omitempty"`
	// The scope of knowledge graph information fields recognized in the returned tag results in Smart Tagging 2.0 and 2.0-custom modes. For more information about knowledge graph information, see [Knowledge graph fields in smart tagging operations](https://help.aliyun.com/document_detail/356383.html). If this parameter is not specified, is empty, or is invalid (not a JSON string), the following fields are returned by default:
	//
	// - movie:
	//
	//     - name: the IP name.
	//
	//     - alias: the IP alias.
	//
	//     - chnl: the category.
	//
	//     - genre: the genre.
	//
	//     - country: the producing country or region.
	//
	//     - language: the language.
	//
	//     - releaseYear: the release year.
	//
	// - music:
	//
	//     - songName: the song name.
	//
	//     - artistName: the artist name.
	//
	//     - artistArea: the region of the artist, such as Chinese, Japanese, Korean, European and American, or other.
	//
	//     - albumName: the album name.
	//
	// - person:
	//
	//     - name: the name.
	//
	//     - gender: the gender.
	//
	//     - citizenship: the citizenship.
	//
	//     - occupation: the occupation.
	//
	//     - classification: the classification.
	//
	//     - nationality: the nationality.
	//
	//     - birthPlace: the birthplace.
	//
	//     - birthDate: the birth date.
	//
	// - landmark:
	//
	//     - name: the name.
	//
	//     - nameEn: the English name.
	//
	//     - description: the description.
	//
	//     - address: the address.
	//
	// - item:
	//
	//     - brandName: the brand name.
	//
	//     - finegrainName: the fine-grained description.
	//
	// example:
	//
	// { "movie":"name,alias,chnl,genre", "music":"songName,artistName", "person":"name,gender" }
	KnowledgeConfig *string `json:"KnowledgeConfig,omitempty" xml:"KnowledgeConfig,omitempty"`
	// The IDs of the custom tag libraries used for recognition. You can select multiple IDs and separate them with commas (,).
	//
	// example:
	//
	// ab***cd,ef***hi
	LabelCustomCategoryIds *string `json:"LabelCustomCategoryIds,omitempty" xml:"LabelCustomCategoryIds,omitempty"`
	// The parameter settings for additional custom label libraries. Currently, only threshold settings are supported.
	//
	// {"threshold": xxx}
	//
	// example:
	//
	// {"threshold": 0.4}
	LabelCustomParamsConfig *string `json:"LabelCustomParamsConfig,omitempty" xml:"LabelCustomParamsConfig,omitempty"`
	// The tagging type. The following types are supported:
	//
	// - **auto**: machine tagging.
	//
	// - **hmi**: human-machine collaboration.
	//
	// example:
	//
	// hmi
	LabelType *string `json:"LabelType,omitempty" xml:"LabelType,omitempty"`
	// The smart tagging version. Default value: 1.0. Valid values:
	//
	// - 1.0: Smart Tagging 1.0.
	//
	// - 2.0: Smart Tagging 2.0 (CPV tags).
	//
	// - 2.0-custom: Smart Tagging 2.0-custom (custom model for CPV tags).
	//
	// example:
	//
	// 1.0
	LabelVersion *string `json:"LabelVersion,omitempty" xml:"LabelVersion,omitempty"`
	// The IDs of the landmark libraries used for recognition. You can select multiple IDs and separate them with commas (,). You can specify system landmark library IDs and custom landmark library IDs. The system landmark library IDs are as follows:
	//
	// - common: general.
	//
	// For custom landmark library IDs, see [Register custom entity photos](https://help.aliyun.com/document_detail/451182.html).
	//
	// example:
	//
	// common
	LandmarkGroupIds *string `json:"LandmarkGroupIds,omitempty" xml:"LandmarkGroupIds,omitempty"`
	// The IDs of the object libraries used for recognition. You can select multiple IDs and separate them with commas (,). You can specify system object library IDs and custom object library IDs. The system object library IDs are as follows:
	//
	// - **general**: general.
	//
	// - **item**: commodities.
	//
	// - **weapon**: weapons.
	//
	// - **animal**: animals.
	//
	// For custom object library IDs, see [Register custom entities](https://help.aliyun.com/document_detail/451180.html).
	//
	// example:
	//
	// general,item,weapon,animal
	ObjectGroupIds       *string `json:"ObjectGroupIds,omitempty" xml:"ObjectGroupIds,omitempty"`
	OwnerAccount         *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId              *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The scenarios of the file to be analyzed. Select appropriate scenarios so that the system can match the applicable algorithm combinations in the background. Valid values:
	//
	// - **search**: search scenario.
	//
	// - **recommend**: recommendation scenario.
	//
	// - Default value: **search**.
	//
	// This parameter is required.
	//
	// example:
	//
	// search
	Scene *string `json:"Scene,omitempty" xml:"Scene,omitempty"`
	// The smart tagging template configuration, passed as a JSON string. Configuration items include the industry, scenarios, and analysis types. The passed configuration items overwrite the corresponding original configurations in the template.
	//
	// example:
	//
	// {"Industry":"common","Scene":"search","AnalyseTypes":"ocr,asr,nlp"}
	TemplateConfig *string `json:"TemplateConfig,omitempty" xml:"TemplateConfig,omitempty"`
	// The custom template name. The name can contain Chinese and English characters and must be up to 120 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// template-example-****
	TemplateName *string `json:"TemplateName,omitempty" xml:"TemplateName,omitempty"`
}

func (s AddSmarttagTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s AddSmarttagTemplateRequest) GoString() string {
	return s.String()
}

func (s *AddSmarttagTemplateRequest) GetAnalyseTypes() *string {
	return s.AnalyseTypes
}

func (s *AddSmarttagTemplateRequest) GetFaceCategoryIds() *string {
	return s.FaceCategoryIds
}

func (s *AddSmarttagTemplateRequest) GetFaceCustomParamsConfig() *string {
	return s.FaceCustomParamsConfig
}

func (s *AddSmarttagTemplateRequest) GetIndustry() *string {
	return s.Industry
}

func (s *AddSmarttagTemplateRequest) GetIsDefault() *bool {
	return s.IsDefault
}

func (s *AddSmarttagTemplateRequest) GetKeywordConfig() *string {
	return s.KeywordConfig
}

func (s *AddSmarttagTemplateRequest) GetKnowledgeConfig() *string {
	return s.KnowledgeConfig
}

func (s *AddSmarttagTemplateRequest) GetLabelCustomCategoryIds() *string {
	return s.LabelCustomCategoryIds
}

func (s *AddSmarttagTemplateRequest) GetLabelCustomParamsConfig() *string {
	return s.LabelCustomParamsConfig
}

func (s *AddSmarttagTemplateRequest) GetLabelType() *string {
	return s.LabelType
}

func (s *AddSmarttagTemplateRequest) GetLabelVersion() *string {
	return s.LabelVersion
}

func (s *AddSmarttagTemplateRequest) GetLandmarkGroupIds() *string {
	return s.LandmarkGroupIds
}

func (s *AddSmarttagTemplateRequest) GetObjectGroupIds() *string {
	return s.ObjectGroupIds
}

func (s *AddSmarttagTemplateRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *AddSmarttagTemplateRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *AddSmarttagTemplateRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *AddSmarttagTemplateRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *AddSmarttagTemplateRequest) GetScene() *string {
	return s.Scene
}

func (s *AddSmarttagTemplateRequest) GetTemplateConfig() *string {
	return s.TemplateConfig
}

func (s *AddSmarttagTemplateRequest) GetTemplateName() *string {
	return s.TemplateName
}

func (s *AddSmarttagTemplateRequest) SetAnalyseTypes(v string) *AddSmarttagTemplateRequest {
	s.AnalyseTypes = &v
	return s
}

func (s *AddSmarttagTemplateRequest) SetFaceCategoryIds(v string) *AddSmarttagTemplateRequest {
	s.FaceCategoryIds = &v
	return s
}

func (s *AddSmarttagTemplateRequest) SetFaceCustomParamsConfig(v string) *AddSmarttagTemplateRequest {
	s.FaceCustomParamsConfig = &v
	return s
}

func (s *AddSmarttagTemplateRequest) SetIndustry(v string) *AddSmarttagTemplateRequest {
	s.Industry = &v
	return s
}

func (s *AddSmarttagTemplateRequest) SetIsDefault(v bool) *AddSmarttagTemplateRequest {
	s.IsDefault = &v
	return s
}

func (s *AddSmarttagTemplateRequest) SetKeywordConfig(v string) *AddSmarttagTemplateRequest {
	s.KeywordConfig = &v
	return s
}

func (s *AddSmarttagTemplateRequest) SetKnowledgeConfig(v string) *AddSmarttagTemplateRequest {
	s.KnowledgeConfig = &v
	return s
}

func (s *AddSmarttagTemplateRequest) SetLabelCustomCategoryIds(v string) *AddSmarttagTemplateRequest {
	s.LabelCustomCategoryIds = &v
	return s
}

func (s *AddSmarttagTemplateRequest) SetLabelCustomParamsConfig(v string) *AddSmarttagTemplateRequest {
	s.LabelCustomParamsConfig = &v
	return s
}

func (s *AddSmarttagTemplateRequest) SetLabelType(v string) *AddSmarttagTemplateRequest {
	s.LabelType = &v
	return s
}

func (s *AddSmarttagTemplateRequest) SetLabelVersion(v string) *AddSmarttagTemplateRequest {
	s.LabelVersion = &v
	return s
}

func (s *AddSmarttagTemplateRequest) SetLandmarkGroupIds(v string) *AddSmarttagTemplateRequest {
	s.LandmarkGroupIds = &v
	return s
}

func (s *AddSmarttagTemplateRequest) SetObjectGroupIds(v string) *AddSmarttagTemplateRequest {
	s.ObjectGroupIds = &v
	return s
}

func (s *AddSmarttagTemplateRequest) SetOwnerAccount(v string) *AddSmarttagTemplateRequest {
	s.OwnerAccount = &v
	return s
}

func (s *AddSmarttagTemplateRequest) SetOwnerId(v int64) *AddSmarttagTemplateRequest {
	s.OwnerId = &v
	return s
}

func (s *AddSmarttagTemplateRequest) SetResourceOwnerAccount(v string) *AddSmarttagTemplateRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *AddSmarttagTemplateRequest) SetResourceOwnerId(v int64) *AddSmarttagTemplateRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *AddSmarttagTemplateRequest) SetScene(v string) *AddSmarttagTemplateRequest {
	s.Scene = &v
	return s
}

func (s *AddSmarttagTemplateRequest) SetTemplateConfig(v string) *AddSmarttagTemplateRequest {
	s.TemplateConfig = &v
	return s
}

func (s *AddSmarttagTemplateRequest) SetTemplateName(v string) *AddSmarttagTemplateRequest {
	s.TemplateName = &v
	return s
}

func (s *AddSmarttagTemplateRequest) Validate() error {
	return dara.Validate(s)
}
