// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInitializeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppQualityCheck(v string) *InitializeRequest
	GetAppQualityCheck() *string
	SetAuthorize(v string) *InitializeRequest
	GetAuthorize() *string
	SetAutoDocPageConfig(v string) *InitializeRequest
	GetAutoDocPageConfig() *string
	SetAutoRegistration(v string) *InitializeRequest
	GetAutoRegistration() *string
	SetCallbackToken(v string) *InitializeRequest
	GetCallbackToken() *string
	SetCallbackUrl(v string) *InitializeRequest
	GetCallbackUrl() *string
	SetChameleonFrameEnable(v string) *InitializeRequest
	GetChameleonFrameEnable() *string
	SetCrop(v string) *InitializeRequest
	GetCrop() *string
	SetDateOfBirth(v string) *InitializeRequest
	GetDateOfBirth() *string
	SetDateOfExpiry(v string) *InitializeRequest
	GetDateOfExpiry() *string
	SetDocName(v string) *InitializeRequest
	GetDocName() *string
	SetDocNo(v string) *InitializeRequest
	GetDocNo() *string
	SetDocPageConfig(v []*string) *InitializeRequest
	GetDocPageConfig() []*string
	SetDocScanMode(v string) *InitializeRequest
	GetDocScanMode() *string
	SetDocType(v string) *InitializeRequest
	GetDocType() *string
	SetDocVideo(v string) *InitializeRequest
	GetDocVideo() *string
	SetDocumentNumber(v string) *InitializeRequest
	GetDocumentNumber() *string
	SetEditOcrResult(v string) *InitializeRequest
	GetEditOcrResult() *string
	SetEmail(v string) *InitializeRequest
	GetEmail() *string
	SetExperienceCode(v string) *InitializeRequest
	GetExperienceCode() *string
	SetFaceAttributeCheck(v string) *InitializeRequest
	GetFaceAttributeCheck() *string
	SetFaceGroupCodes(v string) *InitializeRequest
	GetFaceGroupCodes() *string
	SetFacePictureBase64(v string) *InitializeRequest
	GetFacePictureBase64() *string
	SetFacePictureUrl(v string) *InitializeRequest
	GetFacePictureUrl() *string
	SetFaceRegisterGroupCode(v string) *InitializeRequest
	GetFaceRegisterGroupCode() *string
	SetFaceVerifyThreshold(v string) *InitializeRequest
	GetFaceVerifyThreshold() *string
	SetIdFaceQuality(v string) *InitializeRequest
	GetIdFaceQuality() *string
	SetIdSpoof(v string) *InitializeRequest
	GetIdSpoof() *string
	SetIdThreshold(v string) *InitializeRequest
	GetIdThreshold() *string
	SetIsForceFaceCentered(v string) *InitializeRequest
	GetIsForceFaceCentered() *string
	SetLanguageConfig(v string) *InitializeRequest
	GetLanguageConfig() *string
	SetMRTDInput(v string) *InitializeRequest
	GetMRTDInput() *string
	SetMerchantBizId(v string) *InitializeRequest
	GetMerchantBizId() *string
	SetMerchantUserId(v string) *InitializeRequest
	GetMerchantUserId() *string
	SetMetaInfo(v string) *InitializeRequest
	GetMetaInfo() *string
	SetMobile(v string) *InitializeRequest
	GetMobile() *string
	SetModel(v string) *InitializeRequest
	GetModel() *string
	SetNeedMultiFaceCheck(v string) *InitializeRequest
	GetNeedMultiFaceCheck() *string
	SetOcr(v string) *InitializeRequest
	GetOcr() *string
	SetOcrValueStandard(v string) *InitializeRequest
	GetOcrValueStandard() *string
	SetPages(v string) *InitializeRequest
	GetPages() *string
	SetProcedurePriority(v string) *InitializeRequest
	GetProcedurePriority() *string
	SetProductCode(v string) *InitializeRequest
	GetProductCode() *string
	SetProductFlow(v string) *InitializeRequest
	GetProductFlow() *string
	SetReturnFaces(v string) *InitializeRequest
	GetReturnFaces() *string
	SetReturnUrl(v string) *InitializeRequest
	GetReturnUrl() *string
	SetSaveFacePicture(v string) *InitializeRequest
	GetSaveFacePicture() *string
	SetSceneCode(v string) *InitializeRequest
	GetSceneCode() *string
	SetSecurityLevel(v string) *InitializeRequest
	GetSecurityLevel() *string
	SetShowAlbumIcon(v string) *InitializeRequest
	GetShowAlbumIcon() *string
	SetShowGuidePage(v string) *InitializeRequest
	GetShowGuidePage() *string
	SetShowOcrResult(v string) *InitializeRequest
	GetShowOcrResult() *string
	SetStyleConfig(v string) *InitializeRequest
	GetStyleConfig() *string
	SetTargetFacePicture(v string) *InitializeRequest
	GetTargetFacePicture() *string
	SetTargetFacePictureUrl(v string) *InitializeRequest
	GetTargetFacePictureUrl() *string
	SetTemplateConfig(v string) *InitializeRequest
	GetTemplateConfig() *string
	SetTemplateRanCount(v string) *InitializeRequest
	GetTemplateRanCount() *string
	SetTemplateType(v string) *InitializeRequest
	GetTemplateType() *string
	SetUpdateFaceIfUserExists(v string) *InitializeRequest
	GetUpdateFaceIfUserExists() *string
	SetUseNFC(v string) *InitializeRequest
	GetUseNFC() *string
	SetVerifyModel(v string) *InitializeRequest
	GetVerifyModel() *string
}

type InitializeRequest struct {
	// <warning>This feature is not supported by the **Web SDK**. To use this feature, refer to the App SDK integration guide.</warning>
	//
	// Specifies whether to enable strict face quality detection. Valid values:
	//
	// - Y: Enable (default).
	//
	// - N: Disable.
	//
	// example:
	//
	// N
	AppQualityCheck *string `json:"AppQualityCheck,omitempty" xml:"AppQualityCheck,omitempty"`
	// Specifies whether to enable authoritative identity verification. Currently, this feature applies only to second-generation ID cards in the Chinese mainland. This parameter is an input parameter for IDV products.
	//
	// example:
	//
	// Y
	Authorize *string `json:"Authorize,omitempty" xml:"Authorize,omitempty"`
	// The automatic document page classification configuration. This configuration takes effect only when DocType is a country or region code. You can specify the capture pages based on the specific document type code. For documents that are not configured, only the front side is captured.
	//
	// example:
	//
	// {"BRA01001":"01","BRA01002":"01,02"}
	AutoDocPageConfig *string `json:"AutoDocPageConfig,omitempty" xml:"AutoDocPageConfig,omitempty"`
	// Specifies whether to enable automatic registration.
	//
	// example:
	//
	// 0
	AutoRegistration *string `json:"AutoRegistration,omitempty" xml:"AutoRegistration,omitempty"`
	// The security token used for anti-replay and anti-tampering verification. If this parameter is passed, the CallbackToken field is displayed in the callback URL.
	//
	// example:
	//
	// 7ca5c68d869344ea8eeb30cdfd544544-6358700
	CallbackToken *string `json:"CallbackToken,omitempty" xml:"CallbackToken,omitempty"`
	// The callback notification URL for authentication results. The default callback request method is GET, and the callback URL must start with https. After the authentication is completed, the platform calls back this URL and automatically adds the transactionId, passed, and subcode fields.
	//
	// example:
	//
	// https://www.aliyun.com?callbackToken=1000004826&transactionId=shaxxxx&passed=Y&subCode=200
	CallbackUrl *string `json:"CallbackUrl,omitempty" xml:"CallbackUrl,omitempty"`
	// Specifies whether to enable the adaptive color-changing window border. Valid values:
	//
	// - **Y**: Enable.
	//
	// - **N**: Disable.
	//
	// example:
	//
	// N
	ChameleonFrameEnable *string `json:"ChameleonFrameEnable,omitempty" xml:"ChameleonFrameEnable,omitempty"`
	// Specifies whether to crop the image. This parameter is an input parameter for IDV products.
	//
	// example:
	//
	// N
	Crop *string `json:"Crop,omitempty" xml:"Crop,omitempty"`
	// The date of birth on the document, in the format of YYMMDD (6 digits).
	//
	// Required when **MRTDInput = 2**.
	//
	// example:
	//
	// 900101
	DateOfBirth *string `json:"DateOfBirth,omitempty" xml:"DateOfBirth,omitempty"`
	// The expiration date on the document, in the format of YYMMDD (6 digits).
	//
	// Required when **MRTDInput = 2**.
	//
	// example:
	//
	// 300101
	DateOfExpiry *string `json:"DateOfExpiry,omitempty" xml:"DateOfExpiry,omitempty"`
	// The real name of the user.
	//
	// example:
	//
	// John Doe
	DocName *string `json:"DocName,omitempty" xml:"DocName,omitempty"`
	// The document number of the user.
	//
	// example:
	//
	// 411xxxxxxxxxxx0001
	DocNo *string `json:"DocNo,omitempty" xml:"DocNo,omitempty"`
	// The custom configuration passed by the customer to specify whether to capture more pages.
	DocPageConfig []*string `json:"DocPageConfig,omitempty" xml:"DocPageConfig,omitempty" type:"Repeated"`
	// The photo capture mode for document collection. Valid values:
	//
	// - manual: Manual capture.
	//
	// - auto: Automatic capture (default).
	//
	// example:
	//
	// manual
	DocScanMode *string `json:"DocScanMode,omitempty" xml:"DocScanMode,omitempty"`
	// The document type.
	//
	// >For the eKYC_PRO and ID_OCR_MAX solutions, see the official documentation: https://www.alibabacloud.com/help/zh/ekyc/latest/certificate-code-table?spm=a2c63.p38356.help-menu-445633.d_2_8_2_0.279147abwKAWbr
	//
	// >For the ID_OCR, eKYC, and eYKC_MIN solutions, see the document type list in the official documentation: https://www.alibabacloud.com/help/zh/ekyc/latest/gnhekqy05ni51m4c?spm=a2c63.p38356.help-menu-445633.d_2_3_1_0_0_0.6243244777KoZ7
	//
	// example:
	//
	// 00000001
	DocType *string `json:"DocType,omitempty" xml:"DocType,omitempty"`
	// Specifies whether to store the evidence video. Valid values:
	//
	// - N: Not required (default).
	//
	// - Y: A video of the user\"s face scanning process (a 1 to 2-second video file) is captured during the authentication process and returned through the query API.
	//
	// > Because video files are large, the system drops video files when the network is unstable to prioritize the transmission of images required for authentication.
	//
	// example:
	//
	// N
	DocVideo *string `json:"DocVideo,omitempty" xml:"DocVideo,omitempty"`
	// The document number.
	//
	// Required when **MRTDInput = 2**.
	//
	// example:
	//
	// 610112********0012
	DocumentNumber *string `json:"DocumentNumber,omitempty" xml:"DocumentNumber,omitempty"`
	// Specifies whether the recognition result page is editable during the document OCR recognition phase. Valid values:
	//
	// - **0**: Not editable.
	//
	// - **1*	- (default): Editable.
	//
	// example:
	//
	// 0
	EditOcrResult *string `json:"EditOcrResult,omitempty" xml:"EditOcrResult,omitempty"`
	// The Indonesian email address. This field takes effect only when Authorize is set to T.
	//
	// >
	//
	// > - This field is required only when the Indonesian data source is enabled.
	//
	// example:
	//
	// evxxx@imigxxxxx.go.id
	Email *string `json:"Email,omitempty" xml:"Email,omitempty"`
	// The experience code.
	//
	// example:
	//
	// 9be7b7d0180041219e5ab03ac6dab5fb
	ExperienceCode *string `json:"ExperienceCode,omitempty" xml:"ExperienceCode,omitempty"`
	// Specifies whether to return additional face attribute information. Valid values: N: Do not return (default). Y: Return. The result is located in Result.ExtFaceInfo.FaceAttributeInfo.
	//
	// example:
	//
	// N
	FaceAttributeCheck *string `json:"FaceAttributeCheck,omitempty" xml:"FaceAttributeCheck,omitempty"`
	// The face databases for comparison.
	//
	// example:
	//
	// 0e0c34a77f
	FaceGroupCodes *string `json:"FaceGroupCodes,omitempty" xml:"FaceGroupCodes,omitempty"`
	// The Base64-encoded photo. If you choose to pass the face photo by using FacePictureBase64, check the photo size and do not pass an oversized photo.
	//
	// example:
	//
	// Base64
	FacePictureBase64 *string `json:"FacePictureBase64,omitempty" xml:"FacePictureBase64,omitempty"`
	// The URL of the face photo. The URL must be a publicly accessible HTTP or HTTPS link.
	//
	// example:
	//
	// https://****.jpeg
	FacePictureUrl *string `json:"FacePictureUrl,omitempty" xml:"FacePictureUrl,omitempty"`
	// The face database for registration.
	//
	// example:
	//
	// 0e0c34a77f
	FaceRegisterGroupCode *string `json:"FaceRegisterGroupCode,omitempty" xml:"FaceRegisterGroupCode,omitempty"`
	// The face verification threshold.
	//
	// example:
	//
	// 0.5
	FaceVerifyThreshold *string `json:"FaceVerifyThreshold,omitempty" xml:"FaceVerifyThreshold,omitempty"`
	// The quality of the face image. This parameter is an input parameter for IDV products.
	//
	// example:
	//
	// Y
	IdFaceQuality *string `json:"IdFaceQuality,omitempty" xml:"IdFaceQuality,omitempty"`
	// Specifies whether to enable document anti-spoofing detection. This parameter is an input parameter for IDV products.
	//
	// example:
	//
	// Y
	IdSpoof *string `json:"IdSpoof,omitempty" xml:"IdSpoof,omitempty"`
	// The custom OCR quality detection threshold mode. Valid values:
	//
	// - **0**: Standard mode.
	//
	// - **1**: Strict mode.
	//
	// - **2**: Loose mode.
	//
	// - **3*	- (default): Disable quality detection.
	//
	// example:
	//
	// 0
	IdThreshold *string `json:"IdThreshold,omitempty" xml:"IdThreshold,omitempty"`
	// The forced centering configuration. Specifies whether to intercept when an off-center face is detected on the client. Valid values:
	//
	// - Y: Intercept. The client prompts the user to scan their face again.
	//
	// - N (default): Do not intercept. The largest face in the scanning frame is sent to the server for security detection.
	//
	// example:
	//
	// Y
	IsForceFaceCentered *string `json:"IsForceFaceCentered,omitempty" xml:"IsForceFaceCentered,omitempty"`
	// The language configuration. This parameter is an input parameter for IDV products.
	//
	// example:
	//
	// en
	LanguageConfig *string `json:"LanguageConfig,omitempty" xml:"LanguageConfig,omitempty"`
	// The input source for MRTD verification parameters. This parameter is required to decrypt information when NFC reads the document chip information. Valid values:
	//
	// - **0**: User input.
	//
	// - **1**: OCR reading.
	//
	// - **2**: API input.
	//
	// example:
	//
	// 0
	MRTDInput *string `json:"MRTDInput,omitempty" xml:"MRTDInput,omitempty"`
	// The custom unique business identifier on the merchant side, used for subsequent troubleshooting. It supports a combination of letters and digits, with a maximum length of 32 characters. Make sure the value is unique.
	//
	// example:
	//
	// e0c34a***353888
	MerchantBizId *string `json:"MerchantBizId,omitempty" xml:"MerchantBizId,omitempty"`
	// A custom user ID or another identifier that can identify a specific user, such as a phone number or email address. Desensitize the value of this field in advance, such as by hashing the value.
	//
	// example:
	//
	// 1221****6543
	MerchantUserId *string `json:"MerchantUserId,omitempty" xml:"MerchantUserId,omitempty"`
	// The MetaInfo environment parameter, which must be obtained through the client SDK.
	//
	// example:
	//
	// {\"bioMetaInfo\":\"4.1.0:2916352,0\",\"deviceType\":\"web\",\"ua\":\"Mozilla/5.0 (Macintosh
	MetaInfo *string `json:"MetaInfo,omitempty" xml:"MetaInfo,omitempty"`
	// The Indonesian phone number. The format must be verified (starting with +62, followed by 9 to 11 digits). This field takes effect only when Authorize is set to T.
	//
	// >
	//
	// > - This field is required only when the Indonesian data source is enabled.
	//
	// example:
	//
	// +6281293671234
	Mobile *string `json:"Mobile,omitempty" xml:"Mobile,omitempty"`
	// The type of liveness detection to perform. Valid values:
	//
	// - **LIVENESS*	- (default): Blink liveness detection.
	//
	// - **PHOTINUS_LIVENESS**: Dual detection of blink liveness and photinus liveness.
	//
	// >
	//
	// > - For supported SDK versions, see [SDK release notes](https://www.alibabacloud.com/help/zh/ekyc/latest/sdk-publishing-record?spm=a2c63.p38356.0.i99).
	//
	// > - Dual detection of photinus liveness is not supported on the PC client.
	//
	// example:
	//
	// PHOTINUS_LIVENESS
	Model *string `json:"Model,omitempty" xml:"Model,omitempty"`
	// Specifies whether to intercept when multiple faces are detected on the client. Valid values:
	//
	// - Y: Intercept. The client prompts the user to scan their face again.
	//
	// - N (default): Do not intercept. The largest face in the scanning frame is sent to the server for security detection.
	//
	// example:
	//
	// Y
	NeedMultiFaceCheck *string `json:"NeedMultiFaceCheck,omitempty" xml:"NeedMultiFaceCheck,omitempty"`
	// Specifies whether to enable OCR. This parameter is an input parameter for IDV products.
	//
	// example:
	//
	// Y
	Ocr *string `json:"Ocr,omitempty" xml:"Ocr,omitempty"`
	// Specifies whether to return additional standardized format fields for OCR recognition. Valid values:
	//
	// - 0: No (default).
	//
	// - 1: Yes.
	//
	// example:
	//
	// 0
	OcrValueStandard *string `json:"OcrValueStandard,omitempty" xml:"OcrValueStandard,omitempty"`
	// The capture page configuration. Separate multiple pages with commas. Valid values:
	//
	// - **01**: The portrait side of the document.
	//
	// - **01,02**: The portrait side and the back side of the document.
	//
	// > When this value is set to 01,02, only Chinese ID cards and Vietnamese ID cards are currently supported.
	//
	// example:
	//
	// 01
	Pages *string `json:"Pages,omitempty" xml:"Pages,omitempty"`
	// Specifies whether to allow degraded processing when compatibility issues occur during mobile H5 authentication. Valid values:
	//
	// - **url*	- (default): Degradation is supported. The page displays the authentication URL. Users can copy the URL to open it or switch browsers to continue authentication.
	//
	// - **keep**: Degradation is not supported. The system directly returns the error cause and ends the authentication flow.
	//
	//
	// >
	//
	// > - This switch is not supported on the PC client.
	//
	// > - If the business scenario uses an embedded web page in an app for authentication, set this parameter to keep to disable URL degradation.
	//
	// example:
	//
	// url
	ProcedurePriority *string `json:"ProcedurePriority,omitempty" xml:"ProcedurePriority,omitempty"`
	// The product solution to be integrated.
	//
	// >For more information, see the official documentation: https://www.alibabacloud.com/help/zh/ekyc/latest/product-introduction?spm=a2c63.p38356.0.i1
	//
	// example:
	//
	// eKYC
	ProductCode *string `json:"ProductCode,omitempty" xml:"ProductCode,omitempty"`
	// The sequence orchestration for document and face verification. Valid values:
	//
	// - DOC_FACE (default)
	//
	// - FACE_DOC
	//
	// Note: This parameter is required only when ProductCode is set to KYC_GLOBAL.
	//
	// example:
	//
	// DOC_FACE
	ProductFlow *string `json:"ProductFlow,omitempty" xml:"ProductFlow,omitempty"`
	// The number of duplicate faces returned.
	//
	// example:
	//
	// 1
	ReturnFaces *string `json:"ReturnFaces,omitempty" xml:"ReturnFaces,omitempty"`
	// The client-side callback URL.
	//
	// example:
	//
	// http*****
	ReturnUrl *string `json:"ReturnUrl,omitempty" xml:"ReturnUrl,omitempty"`
	// Specifies whether to save the face picture.
	//
	// example:
	//
	// 0
	SaveFacePicture *string `json:"SaveFacePicture,omitempty" xml:"SaveFacePicture,omitempty"`
	// The scenario code. This parameter is an input parameter for IDV products.
	//
	// example:
	//
	// 123****123
	SceneCode *string `json:"SceneCode,omitempty" xml:"SceneCode,omitempty"`
	// The pattern that represents different security levels of the authentication flow. Valid values:
	//
	// - 01: Normal pattern (default).
	//
	// - 02: safe mode. A relatively strict pattern that is active in high-risk scenarios. This parameter is an input parameter for IDV products.
	//
	// example:
	//
	// 01
	SecurityLevel *string `json:"SecurityLevel,omitempty" xml:"SecurityLevel,omitempty"`
	// Specifies whether to display the album upload entry during the document OCR recognition phase. Valid values:
	//
	// - **1**: Display (default).
	//
	// - **0**: Do not display.
	//
	// example:
	//
	// 1
	ShowAlbumIcon *string `json:"ShowAlbumIcon,omitempty" xml:"ShowAlbumIcon,omitempty"`
	// Specifies whether to display the guide page. Valid values:
	//
	// - **1**: Display (default).
	//
	// - **0**: Do not display.
	//
	// example:
	//
	// 1
	ShowGuidePage *string `json:"ShowGuidePage,omitempty" xml:"ShowGuidePage,omitempty"`
	// Specifies whether to display the recognition result page during the document OCR recognition phase. Valid values:
	//
	// - **1**: Display (default).
	//
	// - **0**: Do not display.
	//
	// example:
	//
	// 1
	ShowOcrResult *string `json:"ShowOcrResult,omitempty" xml:"ShowOcrResult,omitempty"`
	// The custom UI configuration. Convert your custom UI configuration into a JSON string based on the configuration template, and pass it through this API. For more information, see [Customize IDV UI styles](https://www.alibabacloud.com/help/zh/ekyc/latest/idv-kyc-custom-skin?spm=a2c63.p38356.0.i60).
	//
	// example:
	//
	// {
	//
	//   "guidepage:": {****},
	//
	//   "ocrPage": {****},
	//
	//   "ocrResultPage": [****],
	//
	//   "facePage": {****},
	//
	// }
	StyleConfig *string `json:"StyleConfig,omitempty" xml:"StyleConfig,omitempty"`
	// The Base64-encoded portrait photo.
	//
	// example:
	//
	// base64
	TargetFacePicture *string `json:"TargetFacePicture,omitempty" xml:"TargetFacePicture,omitempty"`
	// The URL of the portrait photo. The URL must be a publicly accessible HTTP or HTTPS link.
	//
	// example:
	//
	// https://www.xxxxx.com/1.jpg
	TargetFacePictureUrl *string `json:"TargetFacePictureUrl,omitempty" xml:"TargetFacePictureUrl,omitempty"`
	// The custom action pool configuration for liveness detection.
	//
	// This parameter is required when Model is set to TEMPLATE.
	//
	// Configuration rules: Separate multiple action codes with commas. Best Practices: Include at least one frontal face action (such as blinking), and keep the total number of actions to a maximum of 3.
	//
	// Action code lookup table:
	//
	// - Blink: 01
	//
	// - Open Mouth: 02
	//
	// - Shake Head Left: 03
	//
	// - Shake Head Right: 04
	//
	// - Move Farther: 05
	//
	// - Move Closer: 06
	//
	// - Photinus: 07
	//
	// example:
	//
	// 01,02,07
	TemplateConfig *string `json:"TemplateConfig,omitempty" xml:"TemplateConfig,omitempty"`
	// **[Deprecated]*	- Random mode is no longer recommended. This field is deprecated.
	//
	// example:
	//
	// 2
	TemplateRanCount *string `json:"TemplateRanCount,omitempty" xml:"TemplateRanCount,omitempty"`
	// The execution sequence of liveness detection actions in TemplateConfig.
	//
	// This parameter is required when Model is set to TEMPLATE.
	//
	// - Seq: Execute from left to right in the sequence configured in TemplateConfig.
	//
	// example:
	//
	// Seq
	TemplateType *string `json:"TemplateType,omitempty" xml:"TemplateType,omitempty"`
	// Specifies whether to use the current face to overwrite the existing face when MerchantUserId already exists during automatic registration. Valid values: Y: Overwrite. N: Do not overwrite and return that the UserId already exists.
	//
	// example:
	//
	// N
	UpdateFaceIfUserExists *string `json:"UpdateFaceIfUserExists,omitempty" xml:"UpdateFaceIfUserExists,omitempty"`
	// Specifies whether to enable NFC verification when **DocType*	- is set to 01000000 (global passport). Valid values:
	//
	// - **Y**: Enable.
	//
	// - **N**: Disable.
	//
	// example:
	//
	// N
	UseNFC *string `json:"UseNFC,omitempty" xml:"UseNFC,omitempty"`
	// The type of verification.
	//
	// example:
	//
	// 0
	VerifyModel *string `json:"VerifyModel,omitempty" xml:"VerifyModel,omitempty"`
}

func (s InitializeRequest) String() string {
	return dara.Prettify(s)
}

func (s InitializeRequest) GoString() string {
	return s.String()
}

func (s *InitializeRequest) GetAppQualityCheck() *string {
	return s.AppQualityCheck
}

func (s *InitializeRequest) GetAuthorize() *string {
	return s.Authorize
}

func (s *InitializeRequest) GetAutoDocPageConfig() *string {
	return s.AutoDocPageConfig
}

func (s *InitializeRequest) GetAutoRegistration() *string {
	return s.AutoRegistration
}

func (s *InitializeRequest) GetCallbackToken() *string {
	return s.CallbackToken
}

func (s *InitializeRequest) GetCallbackUrl() *string {
	return s.CallbackUrl
}

func (s *InitializeRequest) GetChameleonFrameEnable() *string {
	return s.ChameleonFrameEnable
}

func (s *InitializeRequest) GetCrop() *string {
	return s.Crop
}

func (s *InitializeRequest) GetDateOfBirth() *string {
	return s.DateOfBirth
}

func (s *InitializeRequest) GetDateOfExpiry() *string {
	return s.DateOfExpiry
}

func (s *InitializeRequest) GetDocName() *string {
	return s.DocName
}

func (s *InitializeRequest) GetDocNo() *string {
	return s.DocNo
}

func (s *InitializeRequest) GetDocPageConfig() []*string {
	return s.DocPageConfig
}

func (s *InitializeRequest) GetDocScanMode() *string {
	return s.DocScanMode
}

func (s *InitializeRequest) GetDocType() *string {
	return s.DocType
}

func (s *InitializeRequest) GetDocVideo() *string {
	return s.DocVideo
}

func (s *InitializeRequest) GetDocumentNumber() *string {
	return s.DocumentNumber
}

func (s *InitializeRequest) GetEditOcrResult() *string {
	return s.EditOcrResult
}

func (s *InitializeRequest) GetEmail() *string {
	return s.Email
}

func (s *InitializeRequest) GetExperienceCode() *string {
	return s.ExperienceCode
}

func (s *InitializeRequest) GetFaceAttributeCheck() *string {
	return s.FaceAttributeCheck
}

func (s *InitializeRequest) GetFaceGroupCodes() *string {
	return s.FaceGroupCodes
}

func (s *InitializeRequest) GetFacePictureBase64() *string {
	return s.FacePictureBase64
}

func (s *InitializeRequest) GetFacePictureUrl() *string {
	return s.FacePictureUrl
}

func (s *InitializeRequest) GetFaceRegisterGroupCode() *string {
	return s.FaceRegisterGroupCode
}

func (s *InitializeRequest) GetFaceVerifyThreshold() *string {
	return s.FaceVerifyThreshold
}

func (s *InitializeRequest) GetIdFaceQuality() *string {
	return s.IdFaceQuality
}

func (s *InitializeRequest) GetIdSpoof() *string {
	return s.IdSpoof
}

func (s *InitializeRequest) GetIdThreshold() *string {
	return s.IdThreshold
}

func (s *InitializeRequest) GetIsForceFaceCentered() *string {
	return s.IsForceFaceCentered
}

func (s *InitializeRequest) GetLanguageConfig() *string {
	return s.LanguageConfig
}

func (s *InitializeRequest) GetMRTDInput() *string {
	return s.MRTDInput
}

func (s *InitializeRequest) GetMerchantBizId() *string {
	return s.MerchantBizId
}

func (s *InitializeRequest) GetMerchantUserId() *string {
	return s.MerchantUserId
}

func (s *InitializeRequest) GetMetaInfo() *string {
	return s.MetaInfo
}

func (s *InitializeRequest) GetMobile() *string {
	return s.Mobile
}

func (s *InitializeRequest) GetModel() *string {
	return s.Model
}

func (s *InitializeRequest) GetNeedMultiFaceCheck() *string {
	return s.NeedMultiFaceCheck
}

func (s *InitializeRequest) GetOcr() *string {
	return s.Ocr
}

func (s *InitializeRequest) GetOcrValueStandard() *string {
	return s.OcrValueStandard
}

func (s *InitializeRequest) GetPages() *string {
	return s.Pages
}

func (s *InitializeRequest) GetProcedurePriority() *string {
	return s.ProcedurePriority
}

func (s *InitializeRequest) GetProductCode() *string {
	return s.ProductCode
}

func (s *InitializeRequest) GetProductFlow() *string {
	return s.ProductFlow
}

func (s *InitializeRequest) GetReturnFaces() *string {
	return s.ReturnFaces
}

func (s *InitializeRequest) GetReturnUrl() *string {
	return s.ReturnUrl
}

func (s *InitializeRequest) GetSaveFacePicture() *string {
	return s.SaveFacePicture
}

func (s *InitializeRequest) GetSceneCode() *string {
	return s.SceneCode
}

func (s *InitializeRequest) GetSecurityLevel() *string {
	return s.SecurityLevel
}

func (s *InitializeRequest) GetShowAlbumIcon() *string {
	return s.ShowAlbumIcon
}

func (s *InitializeRequest) GetShowGuidePage() *string {
	return s.ShowGuidePage
}

func (s *InitializeRequest) GetShowOcrResult() *string {
	return s.ShowOcrResult
}

func (s *InitializeRequest) GetStyleConfig() *string {
	return s.StyleConfig
}

func (s *InitializeRequest) GetTargetFacePicture() *string {
	return s.TargetFacePicture
}

func (s *InitializeRequest) GetTargetFacePictureUrl() *string {
	return s.TargetFacePictureUrl
}

func (s *InitializeRequest) GetTemplateConfig() *string {
	return s.TemplateConfig
}

func (s *InitializeRequest) GetTemplateRanCount() *string {
	return s.TemplateRanCount
}

func (s *InitializeRequest) GetTemplateType() *string {
	return s.TemplateType
}

func (s *InitializeRequest) GetUpdateFaceIfUserExists() *string {
	return s.UpdateFaceIfUserExists
}

func (s *InitializeRequest) GetUseNFC() *string {
	return s.UseNFC
}

func (s *InitializeRequest) GetVerifyModel() *string {
	return s.VerifyModel
}

func (s *InitializeRequest) SetAppQualityCheck(v string) *InitializeRequest {
	s.AppQualityCheck = &v
	return s
}

func (s *InitializeRequest) SetAuthorize(v string) *InitializeRequest {
	s.Authorize = &v
	return s
}

func (s *InitializeRequest) SetAutoDocPageConfig(v string) *InitializeRequest {
	s.AutoDocPageConfig = &v
	return s
}

func (s *InitializeRequest) SetAutoRegistration(v string) *InitializeRequest {
	s.AutoRegistration = &v
	return s
}

func (s *InitializeRequest) SetCallbackToken(v string) *InitializeRequest {
	s.CallbackToken = &v
	return s
}

func (s *InitializeRequest) SetCallbackUrl(v string) *InitializeRequest {
	s.CallbackUrl = &v
	return s
}

func (s *InitializeRequest) SetChameleonFrameEnable(v string) *InitializeRequest {
	s.ChameleonFrameEnable = &v
	return s
}

func (s *InitializeRequest) SetCrop(v string) *InitializeRequest {
	s.Crop = &v
	return s
}

func (s *InitializeRequest) SetDateOfBirth(v string) *InitializeRequest {
	s.DateOfBirth = &v
	return s
}

func (s *InitializeRequest) SetDateOfExpiry(v string) *InitializeRequest {
	s.DateOfExpiry = &v
	return s
}

func (s *InitializeRequest) SetDocName(v string) *InitializeRequest {
	s.DocName = &v
	return s
}

func (s *InitializeRequest) SetDocNo(v string) *InitializeRequest {
	s.DocNo = &v
	return s
}

func (s *InitializeRequest) SetDocPageConfig(v []*string) *InitializeRequest {
	s.DocPageConfig = v
	return s
}

func (s *InitializeRequest) SetDocScanMode(v string) *InitializeRequest {
	s.DocScanMode = &v
	return s
}

func (s *InitializeRequest) SetDocType(v string) *InitializeRequest {
	s.DocType = &v
	return s
}

func (s *InitializeRequest) SetDocVideo(v string) *InitializeRequest {
	s.DocVideo = &v
	return s
}

func (s *InitializeRequest) SetDocumentNumber(v string) *InitializeRequest {
	s.DocumentNumber = &v
	return s
}

func (s *InitializeRequest) SetEditOcrResult(v string) *InitializeRequest {
	s.EditOcrResult = &v
	return s
}

func (s *InitializeRequest) SetEmail(v string) *InitializeRequest {
	s.Email = &v
	return s
}

func (s *InitializeRequest) SetExperienceCode(v string) *InitializeRequest {
	s.ExperienceCode = &v
	return s
}

func (s *InitializeRequest) SetFaceAttributeCheck(v string) *InitializeRequest {
	s.FaceAttributeCheck = &v
	return s
}

func (s *InitializeRequest) SetFaceGroupCodes(v string) *InitializeRequest {
	s.FaceGroupCodes = &v
	return s
}

func (s *InitializeRequest) SetFacePictureBase64(v string) *InitializeRequest {
	s.FacePictureBase64 = &v
	return s
}

func (s *InitializeRequest) SetFacePictureUrl(v string) *InitializeRequest {
	s.FacePictureUrl = &v
	return s
}

func (s *InitializeRequest) SetFaceRegisterGroupCode(v string) *InitializeRequest {
	s.FaceRegisterGroupCode = &v
	return s
}

func (s *InitializeRequest) SetFaceVerifyThreshold(v string) *InitializeRequest {
	s.FaceVerifyThreshold = &v
	return s
}

func (s *InitializeRequest) SetIdFaceQuality(v string) *InitializeRequest {
	s.IdFaceQuality = &v
	return s
}

func (s *InitializeRequest) SetIdSpoof(v string) *InitializeRequest {
	s.IdSpoof = &v
	return s
}

func (s *InitializeRequest) SetIdThreshold(v string) *InitializeRequest {
	s.IdThreshold = &v
	return s
}

func (s *InitializeRequest) SetIsForceFaceCentered(v string) *InitializeRequest {
	s.IsForceFaceCentered = &v
	return s
}

func (s *InitializeRequest) SetLanguageConfig(v string) *InitializeRequest {
	s.LanguageConfig = &v
	return s
}

func (s *InitializeRequest) SetMRTDInput(v string) *InitializeRequest {
	s.MRTDInput = &v
	return s
}

func (s *InitializeRequest) SetMerchantBizId(v string) *InitializeRequest {
	s.MerchantBizId = &v
	return s
}

func (s *InitializeRequest) SetMerchantUserId(v string) *InitializeRequest {
	s.MerchantUserId = &v
	return s
}

func (s *InitializeRequest) SetMetaInfo(v string) *InitializeRequest {
	s.MetaInfo = &v
	return s
}

func (s *InitializeRequest) SetMobile(v string) *InitializeRequest {
	s.Mobile = &v
	return s
}

func (s *InitializeRequest) SetModel(v string) *InitializeRequest {
	s.Model = &v
	return s
}

func (s *InitializeRequest) SetNeedMultiFaceCheck(v string) *InitializeRequest {
	s.NeedMultiFaceCheck = &v
	return s
}

func (s *InitializeRequest) SetOcr(v string) *InitializeRequest {
	s.Ocr = &v
	return s
}

func (s *InitializeRequest) SetOcrValueStandard(v string) *InitializeRequest {
	s.OcrValueStandard = &v
	return s
}

func (s *InitializeRequest) SetPages(v string) *InitializeRequest {
	s.Pages = &v
	return s
}

func (s *InitializeRequest) SetProcedurePriority(v string) *InitializeRequest {
	s.ProcedurePriority = &v
	return s
}

func (s *InitializeRequest) SetProductCode(v string) *InitializeRequest {
	s.ProductCode = &v
	return s
}

func (s *InitializeRequest) SetProductFlow(v string) *InitializeRequest {
	s.ProductFlow = &v
	return s
}

func (s *InitializeRequest) SetReturnFaces(v string) *InitializeRequest {
	s.ReturnFaces = &v
	return s
}

func (s *InitializeRequest) SetReturnUrl(v string) *InitializeRequest {
	s.ReturnUrl = &v
	return s
}

func (s *InitializeRequest) SetSaveFacePicture(v string) *InitializeRequest {
	s.SaveFacePicture = &v
	return s
}

func (s *InitializeRequest) SetSceneCode(v string) *InitializeRequest {
	s.SceneCode = &v
	return s
}

func (s *InitializeRequest) SetSecurityLevel(v string) *InitializeRequest {
	s.SecurityLevel = &v
	return s
}

func (s *InitializeRequest) SetShowAlbumIcon(v string) *InitializeRequest {
	s.ShowAlbumIcon = &v
	return s
}

func (s *InitializeRequest) SetShowGuidePage(v string) *InitializeRequest {
	s.ShowGuidePage = &v
	return s
}

func (s *InitializeRequest) SetShowOcrResult(v string) *InitializeRequest {
	s.ShowOcrResult = &v
	return s
}

func (s *InitializeRequest) SetStyleConfig(v string) *InitializeRequest {
	s.StyleConfig = &v
	return s
}

func (s *InitializeRequest) SetTargetFacePicture(v string) *InitializeRequest {
	s.TargetFacePicture = &v
	return s
}

func (s *InitializeRequest) SetTargetFacePictureUrl(v string) *InitializeRequest {
	s.TargetFacePictureUrl = &v
	return s
}

func (s *InitializeRequest) SetTemplateConfig(v string) *InitializeRequest {
	s.TemplateConfig = &v
	return s
}

func (s *InitializeRequest) SetTemplateRanCount(v string) *InitializeRequest {
	s.TemplateRanCount = &v
	return s
}

func (s *InitializeRequest) SetTemplateType(v string) *InitializeRequest {
	s.TemplateType = &v
	return s
}

func (s *InitializeRequest) SetUpdateFaceIfUserExists(v string) *InitializeRequest {
	s.UpdateFaceIfUserExists = &v
	return s
}

func (s *InitializeRequest) SetUseNFC(v string) *InitializeRequest {
	s.UseNFC = &v
	return s
}

func (s *InitializeRequest) SetVerifyModel(v string) *InitializeRequest {
	s.VerifyModel = &v
	return s
}

func (s *InitializeRequest) Validate() error {
	return dara.Validate(s)
}
