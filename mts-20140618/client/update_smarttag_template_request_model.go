// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSmarttagTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAnalyseTypes(v string) *UpdateSmarttagTemplateRequest
	GetAnalyseTypes() *string
	SetFaceCategoryIds(v string) *UpdateSmarttagTemplateRequest
	GetFaceCategoryIds() *string
	SetFaceCustomParamsConfig(v string) *UpdateSmarttagTemplateRequest
	GetFaceCustomParamsConfig() *string
	SetIndustry(v string) *UpdateSmarttagTemplateRequest
	GetIndustry() *string
	SetIsDefault(v bool) *UpdateSmarttagTemplateRequest
	GetIsDefault() *bool
	SetKeywordConfig(v string) *UpdateSmarttagTemplateRequest
	GetKeywordConfig() *string
	SetKnowledgeConfig(v string) *UpdateSmarttagTemplateRequest
	GetKnowledgeConfig() *string
	SetLabelType(v string) *UpdateSmarttagTemplateRequest
	GetLabelType() *string
	SetLabelVersion(v string) *UpdateSmarttagTemplateRequest
	GetLabelVersion() *string
	SetLandmarkGroupIds(v string) *UpdateSmarttagTemplateRequest
	GetLandmarkGroupIds() *string
	SetObjectGroupIds(v string) *UpdateSmarttagTemplateRequest
	GetObjectGroupIds() *string
	SetOwnerAccount(v string) *UpdateSmarttagTemplateRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *UpdateSmarttagTemplateRequest
	GetOwnerId() *int64
	SetResourceOwnerAccount(v string) *UpdateSmarttagTemplateRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *UpdateSmarttagTemplateRequest
	GetResourceOwnerId() *int64
	SetScene(v string) *UpdateSmarttagTemplateRequest
	GetScene() *string
	SetTemplateConfig(v string) *UpdateSmarttagTemplateRequest
	GetTemplateConfig() *string
	SetTemplateId(v string) *UpdateSmarttagTemplateRequest
	GetTemplateId() *string
	SetTemplateName(v string) *UpdateSmarttagTemplateRequest
	GetTemplateName() *string
}

type UpdateSmarttagTemplateRequest struct {
	// The analysis types. You can specify multiple types and separate them with commas (,). Valid values:
	//
	// - **ocr**: recognizes labels from text in images.
	//
	// - **asr**: recognizes labels from audio speech.
	//
	// - **classification**: video categorization.
	//
	// - **shows**: recognizes TV shows in videos.
	//
	// - **face**: recognizes faces in videos.
	//
	// - **role**: recognizes character roles in videos.
	//
	// - **object**: recognizes objects in videos.
	//
	// - **tvstation**: recognizes TV station logos in videos.
	//
	// - **action**: recognizes actions and events in videos.
	//
	// - **emotion**: recognizes facial expressions in videos.
	//
	// - **landmark**: recognizes landmarks in videos.
	//
	// - **scene**: recognizes scenarios in videos.
	//
	// - **movielp**: recognizes movie IPs in videos.
	//
	// - **subtitle**: the caption fetch feature.
	//
	// example:
	//
	// ocr,asr
	AnalyseTypes *string `json:"AnalyseTypes,omitempty" xml:"AnalyseTypes,omitempty"`
	// The IDs of the face libraries used for recognition. You can specify multiple IDs and separate them with commas (,). You can specify system face library IDs and custom face library IDs. The system face library IDs are as follows:
	//
	// - **celebrity**: celebrities.
	//
	// - **politician**: politicians.
	//
	// - **sensitive**: sensitive figures.
	//
	// Default value: **celebrity**, **politician**, and **sensitive**.
	//
	// > For more information about custom face library IDs, see [Custom face API description](https://help.aliyun.com/document_detail/187777.html).
	//
	// example:
	//
	// celebrity
	FaceCategoryIds *string `json:"FaceCategoryIds,omitempty" xml:"FaceCategoryIds,omitempty"`
	// The parameters for the face algorithm in JSON string format. Currently, the face detection threshold and face recognition threshold are supported.
	//
	// - **faceDetThreshold**: the face detection threshold. Default value: 0.999. This parameter takes effect only for unknown face analysis.
	//
	// - **faceRegThreshold**: the face recognition threshold. Default value: 0.9.
	//
	// example:
	//
	// { "faceDetThreshold":0.999, "faceRegThreshold":0.9 }
	FaceCustomParamsConfig *string `json:"FaceCustomParamsConfig,omitempty" xml:"FaceCustomParamsConfig,omitempty"`
	// The industry of the file to be analyzed. Default value: **common*	- (general industry). Select an appropriate industry so that the system can match the algorithm combination applicable to the industry in the background. Valid values:
	//
	// - **microVideo**: short video industry.
	//
	// - **common**: general industry.
	//
	// example:
	//
	// common
	Industry *string `json:"Industry,omitempty" xml:"Industry,omitempty"`
	// Specifies whether the template is the default template. Valid values:
	//
	// - **true**: yes.
	//
	// - **false**: no.
	//
	// Default value: **false**. A user can have only one default template.
	//
	// example:
	//
	// true
	IsDefault *bool `json:"IsDefault,omitempty" xml:"IsDefault,omitempty"`
	// The keyword tag configuration. The type parameter specifies the part-of-speech categories. You can specify multiple categories and separate them with commas (,). Valid values:
	//
	// - name: person name
	//
	// - location: location name
	//
	// - organization: organization name
	//
	// - other: other
	//
	// > If KeywordConfig is not passed, the Keyword field is invalid (not a JSON string), KeywordsConfig does not contain the type field, or the type field is invalid, keywords of all types are returned by default.
	//
	// example:
	//
	// { "type": "name,location,organization,other" }
	KeywordConfig *string `json:"KeywordConfig,omitempty" xml:"KeywordConfig,omitempty"`
	// The field scope of the knowledge graph information recognized in the returned tag results in Smart Tag 2.0 and 2.0-custom modes. For more information about the knowledge graph, see [Description of knowledge graph fields in smart tag operations](https://help.aliyun.com/document_detail/356383.html). If this parameter is not specified, is empty, or is invalid (not a JSON string), the following fields are returned by default:
	//
	// - movie:
	//
	//     - name: IP name
	//
	//     - alias: IP alias
	//
	//     - chnl: category
	//
	//     - genre: genre
	//
	//     - country: producing country or region
	//
	//     - language: language
	//
	//     - releaseYear: release year
	//
	// - music:
	//
	//     - songName: song name
	//
	//     - artistName: artist name
	//
	//     - artistArea: artist region, such as Chinese, Japanese, Korean, European and American, or other
	//
	//     - albumName: album name
	//
	// - person:
	//
	//     - name: name
	//
	//     - gender: gender
	//
	//     - citizenship: nationality
	//
	//     - occupation: occupation
	//
	//     - classification: category
	//
	//     - nationality: ethnicity
	//
	//     - birthPlace: birthplace
	//
	//     - birthDate: date of birth
	//
	// - landmark:
	//
	//     - name: name
	//
	//     - nameEn: English name
	//
	//     - description: description
	//
	//     - address: address
	//
	// - item:
	//
	//     - brandName: brand
	//
	//     - finegrainName: fine-grained description
	//
	// example:
	//
	// { "movie":"name,alias,chnl,genre", "music":"songName,artistName", "person":"name,gender" }
	KnowledgeConfig *string `json:"KnowledgeConfig,omitempty" xml:"KnowledgeConfig,omitempty"`
	// The tagging type. Default value: **auto**. Valid values:
	//
	// - **auto**: machine tagging.
	//
	// - **hmi**: human-machine collaboration.
	//
	// example:
	//
	// hmi
	LabelType *string `json:"LabelType,omitempty" xml:"LabelType,omitempty"`
	// The smart tag version. Default value: 1.0. Valid values:
	//
	// - 1.0: Smart Tag 1.0.
	//
	// - 2.0: Smart Tag 2.0 (CPV tags).
	//
	// - 2.0-custom: Smart Tag 2.0-custom (custom model for CPV tags).
	//
	// example:
	//
	// 1.0
	LabelVersion *string `json:"LabelVersion,omitempty" xml:"LabelVersion,omitempty"`
	// The IDs of the landmark libraries used for recognition. You can specify multiple IDs and separate them with commas (,). You can specify system landmark library IDs and custom landmark library IDs. The system landmark library IDs are as follows:
	//
	// - **common**: general.
	//
	// - For more information about custom landmark library IDs, see the description of the [Register custom entity photo](https://help.aliyun.com/document_detail/451182.html) operation.
	//
	// example:
	//
	// common
	LandmarkGroupIds *string `json:"LandmarkGroupIds,omitempty" xml:"LandmarkGroupIds,omitempty"`
	// The IDs of the object libraries used for recognition. You can specify multiple IDs and separate them with commas (,). You can specify system object library IDs and custom object library IDs. The system object library IDs are as follows:
	//
	// - **general**: general.
	//
	// - **item**: commodities.
	//
	// - **weapon**: weapons.
	//
	// - **animal**: animals.
	//
	// - For more information about custom object library IDs, see the description of the [Register custom entity](https://help.aliyun.com/document_detail/451180.html) operation.
	//
	// example:
	//
	// general,item,weapon,animal
	ObjectGroupIds       *string `json:"ObjectGroupIds,omitempty" xml:"ObjectGroupIds,omitempty"`
	OwnerAccount         *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId              *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The scenario. Select an appropriate scenario so that the system can match the applicable algorithm combination in the background. Valid values:
	//
	// - **search**: search scenario.
	//
	// - **recommend**: recommendation scenario.
	//
	// - Default value: **search**.
	//
	// example:
	//
	// search
	Scene *string `json:"Scene,omitempty" xml:"Scene,omitempty"`
	// The smart tag template configuration in JSON character string format. Configuration items include the industry, scenarios, and analysis types. The passed configuration items overwrite the corresponding original configurations in the template.
	//
	// example:
	//
	// {"Industry":"common","Scene":"search","AnalyseTypes":"ocr,asr,nlp"}
	TemplateConfig *string `json:"TemplateConfig,omitempty" xml:"TemplateConfig,omitempty"`
	// The template ID. You can obtain the ID from the response parameters of the [Add template](https://help.aliyun.com/document_detail/187759.html) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 05de22f255284c7a8d2aab535dde****
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
	// The custom template name. The name can contain Chinese and English characters and must be up to 120 characters in length.
	//
	// example:
	//
	// template-example-****
	TemplateName *string `json:"TemplateName,omitempty" xml:"TemplateName,omitempty"`
}

func (s UpdateSmarttagTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateSmarttagTemplateRequest) GoString() string {
	return s.String()
}

func (s *UpdateSmarttagTemplateRequest) GetAnalyseTypes() *string {
	return s.AnalyseTypes
}

func (s *UpdateSmarttagTemplateRequest) GetFaceCategoryIds() *string {
	return s.FaceCategoryIds
}

func (s *UpdateSmarttagTemplateRequest) GetFaceCustomParamsConfig() *string {
	return s.FaceCustomParamsConfig
}

func (s *UpdateSmarttagTemplateRequest) GetIndustry() *string {
	return s.Industry
}

func (s *UpdateSmarttagTemplateRequest) GetIsDefault() *bool {
	return s.IsDefault
}

func (s *UpdateSmarttagTemplateRequest) GetKeywordConfig() *string {
	return s.KeywordConfig
}

func (s *UpdateSmarttagTemplateRequest) GetKnowledgeConfig() *string {
	return s.KnowledgeConfig
}

func (s *UpdateSmarttagTemplateRequest) GetLabelType() *string {
	return s.LabelType
}

func (s *UpdateSmarttagTemplateRequest) GetLabelVersion() *string {
	return s.LabelVersion
}

func (s *UpdateSmarttagTemplateRequest) GetLandmarkGroupIds() *string {
	return s.LandmarkGroupIds
}

func (s *UpdateSmarttagTemplateRequest) GetObjectGroupIds() *string {
	return s.ObjectGroupIds
}

func (s *UpdateSmarttagTemplateRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *UpdateSmarttagTemplateRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *UpdateSmarttagTemplateRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *UpdateSmarttagTemplateRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *UpdateSmarttagTemplateRequest) GetScene() *string {
	return s.Scene
}

func (s *UpdateSmarttagTemplateRequest) GetTemplateConfig() *string {
	return s.TemplateConfig
}

func (s *UpdateSmarttagTemplateRequest) GetTemplateId() *string {
	return s.TemplateId
}

func (s *UpdateSmarttagTemplateRequest) GetTemplateName() *string {
	return s.TemplateName
}

func (s *UpdateSmarttagTemplateRequest) SetAnalyseTypes(v string) *UpdateSmarttagTemplateRequest {
	s.AnalyseTypes = &v
	return s
}

func (s *UpdateSmarttagTemplateRequest) SetFaceCategoryIds(v string) *UpdateSmarttagTemplateRequest {
	s.FaceCategoryIds = &v
	return s
}

func (s *UpdateSmarttagTemplateRequest) SetFaceCustomParamsConfig(v string) *UpdateSmarttagTemplateRequest {
	s.FaceCustomParamsConfig = &v
	return s
}

func (s *UpdateSmarttagTemplateRequest) SetIndustry(v string) *UpdateSmarttagTemplateRequest {
	s.Industry = &v
	return s
}

func (s *UpdateSmarttagTemplateRequest) SetIsDefault(v bool) *UpdateSmarttagTemplateRequest {
	s.IsDefault = &v
	return s
}

func (s *UpdateSmarttagTemplateRequest) SetKeywordConfig(v string) *UpdateSmarttagTemplateRequest {
	s.KeywordConfig = &v
	return s
}

func (s *UpdateSmarttagTemplateRequest) SetKnowledgeConfig(v string) *UpdateSmarttagTemplateRequest {
	s.KnowledgeConfig = &v
	return s
}

func (s *UpdateSmarttagTemplateRequest) SetLabelType(v string) *UpdateSmarttagTemplateRequest {
	s.LabelType = &v
	return s
}

func (s *UpdateSmarttagTemplateRequest) SetLabelVersion(v string) *UpdateSmarttagTemplateRequest {
	s.LabelVersion = &v
	return s
}

func (s *UpdateSmarttagTemplateRequest) SetLandmarkGroupIds(v string) *UpdateSmarttagTemplateRequest {
	s.LandmarkGroupIds = &v
	return s
}

func (s *UpdateSmarttagTemplateRequest) SetObjectGroupIds(v string) *UpdateSmarttagTemplateRequest {
	s.ObjectGroupIds = &v
	return s
}

func (s *UpdateSmarttagTemplateRequest) SetOwnerAccount(v string) *UpdateSmarttagTemplateRequest {
	s.OwnerAccount = &v
	return s
}

func (s *UpdateSmarttagTemplateRequest) SetOwnerId(v int64) *UpdateSmarttagTemplateRequest {
	s.OwnerId = &v
	return s
}

func (s *UpdateSmarttagTemplateRequest) SetResourceOwnerAccount(v string) *UpdateSmarttagTemplateRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *UpdateSmarttagTemplateRequest) SetResourceOwnerId(v int64) *UpdateSmarttagTemplateRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *UpdateSmarttagTemplateRequest) SetScene(v string) *UpdateSmarttagTemplateRequest {
	s.Scene = &v
	return s
}

func (s *UpdateSmarttagTemplateRequest) SetTemplateConfig(v string) *UpdateSmarttagTemplateRequest {
	s.TemplateConfig = &v
	return s
}

func (s *UpdateSmarttagTemplateRequest) SetTemplateId(v string) *UpdateSmarttagTemplateRequest {
	s.TemplateId = &v
	return s
}

func (s *UpdateSmarttagTemplateRequest) SetTemplateName(v string) *UpdateSmarttagTemplateRequest {
	s.TemplateName = &v
	return s
}

func (s *UpdateSmarttagTemplateRequest) Validate() error {
	return dara.Validate(s)
}
