// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"context"
	openapiutil "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	"github.com/alibabacloud-go/tea/dara"
)

// Summary:
//
// Adds a face image to a specified face group.
//
// @param request - AddFaceRecordRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddFaceRecordResponse
func (client *Client) AddFaceRecordWithContext(ctx context.Context, request *AddFaceRecordRequest, runtime *dara.RuntimeOptions) (_result *AddFaceRecordResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.FaceGroupCode) {
		body["FaceGroupCode"] = request.FaceGroupCode
	}

	if !dara.IsNil(request.FacePicture) {
		body["FacePicture"] = request.FacePicture
	}

	if !dara.IsNil(request.FacePictureFile) {
		body["FacePictureFile"] = request.FacePictureFile
	}

	if !dara.IsNil(request.FacePictureUrl) {
		body["FacePictureUrl"] = request.FacePictureUrl
	}

	if !dara.IsNil(request.FaceQualityCheck) {
		body["FaceQualityCheck"] = request.FaceQualityCheck
	}

	if !dara.IsNil(request.MerchantUserId) {
		body["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.ProductCode) {
		body["ProductCode"] = request.ProductCode
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddFaceRecord"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddFaceRecordResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Compares the similarity of addresses.
//
// Description:
//
// Standardizes and compares two addresses to check for consistency.
//
// @param request - AddressCompareIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddressCompareIntlResponse
func (client *Client) AddressCompareIntlWithContext(ctx context.Context, request *AddressCompareIntlRequest, runtime *dara.RuntimeOptions) (_result *AddressCompareIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DefaultCountry) {
		query["DefaultCountry"] = request.DefaultCountry
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.Text1) {
		query["Text1"] = request.Text1
	}

	if !dara.IsNil(request.Text2) {
		query["Text2"] = request.Text2
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddressCompareIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddressCompareIntlResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Deprecated: OpenAPI AddressVerifyIntl is deprecated, please use Cloudauth-intl::2022-08-09::AddressVerifyV2Intl instead.
//
// Summary:
//
// Verifies whether a provided address belongs to the regular residence of a user based on carrier capabilities by using a mobile phone number and an address or coordinates.
//
// Description:
//
// Verifies whether a provided address belongs to the regular residence of a user based on carrier capabilities by using a mobile phone number and an address or coordinates.
//
// @param request - AddressVerifyIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddressVerifyIntlResponse
func (client *Client) AddressVerifyIntlWithContext(ctx context.Context, request *AddressVerifyIntlRequest, runtime *dara.RuntimeOptions) (_result *AddressVerifyIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AddressType) {
		query["AddressType"] = request.AddressType
	}

	if !dara.IsNil(request.DefaultCity) {
		query["DefaultCity"] = request.DefaultCity
	}

	if !dara.IsNil(request.DefaultCountry) {
		query["DefaultCountry"] = request.DefaultCountry
	}

	if !dara.IsNil(request.DefaultDistrict) {
		query["DefaultDistrict"] = request.DefaultDistrict
	}

	if !dara.IsNil(request.DefaultProvince) {
		query["DefaultProvince"] = request.DefaultProvince
	}

	if !dara.IsNil(request.Latitude) {
		query["Latitude"] = request.Latitude
	}

	if !dara.IsNil(request.Longitude) {
		query["Longitude"] = request.Longitude
	}

	if !dara.IsNil(request.Mobile) {
		query["Mobile"] = request.Mobile
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.Text) {
		query["Text"] = request.Text
	}

	if !dara.IsNil(request.VerifyType) {
		query["VerifyType"] = request.VerifyType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddressVerifyIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddressVerifyIntlResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Verifies the device address.
//
// Description:
//
// Determines whether the current device is located in an allowed country based on device-related information.
//
// @param request - AddressVerifyProRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddressVerifyProResponse
func (client *Client) AddressVerifyProWithContext(ctx context.Context, request *AddressVerifyProRequest, runtime *dara.RuntimeOptions) (_result *AddressVerifyProResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AllowedCountry) {
		body["AllowedCountry"] = request.AllowedCountry
	}

	if !dara.IsNil(request.DeviceToken) {
		body["DeviceToken"] = request.DeviceToken
	}

	if !dara.IsNil(request.ProductCode) {
		body["ProductCode"] = request.ProductCode
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddressVerifyPro"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddressVerifyProResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Verifies an address.
//
// @param request - AddressVerifyV2IntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddressVerifyV2IntlResponse
func (client *Client) AddressVerifyV2IntlWithContext(ctx context.Context, request *AddressVerifyV2IntlRequest, runtime *dara.RuntimeOptions) (_result *AddressVerifyV2IntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DeviceToken) {
		query["DeviceToken"] = request.DeviceToken
	}

	if !dara.IsNil(request.Mobile) {
		query["Mobile"] = request.Mobile
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.RegCountry) {
		query["RegCountry"] = request.RegCountry
	}

	if !dara.IsNil(request.Text) {
		query["Text"] = request.Text
	}

	if !dara.IsNil(request.VerifyType) {
		query["VerifyType"] = request.VerifyType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddressVerifyV2Intl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddressVerifyV2IntlResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Provides the API operation for bank card elements, including two-element, three-element, and four-element bank card information.
//
// Description:
//
// Verifies bank card information, including two-element verification (name and bank card number), three-element verification (name, ID card number, and bank card number), and four-element verification (name, ID card number, mobile phone number, and bank card number).
//
// @param request - BankMetaVerifyIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BankMetaVerifyIntlResponse
func (client *Client) BankMetaVerifyIntlWithContext(ctx context.Context, request *BankMetaVerifyIntlRequest, runtime *dara.RuntimeOptions) (_result *BankMetaVerifyIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BankCard) {
		query["BankCard"] = request.BankCard
	}

	if !dara.IsNil(request.IdentifyNum) {
		query["IdentifyNum"] = request.IdentifyNum
	}

	if !dara.IsNil(request.IdentityType) {
		query["IdentityType"] = request.IdentityType
	}

	if !dara.IsNil(request.Mobile) {
		query["Mobile"] = request.Mobile
	}

	if !dara.IsNil(request.ParamType) {
		query["ParamType"] = request.ParamType
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.ProductType) {
		query["ProductType"] = request.ProductType
	}

	if !dara.IsNil(request.UserName) {
		query["UserName"] = request.UserName
	}

	if !dara.IsNil(request.VerifyMode) {
		query["VerifyMode"] = request.VerifyMode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BankMetaVerifyIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BankMetaVerifyIntlResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Deprecated: OpenAPI CardOcr is deprecated, please use Cloudauth-intl::2022-08-09::DocOcr instead.
//
// Summary:
//
// Performs OCR on ID cards and certificates through a server-side API.
//
// @param request - CardOcrRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CardOcrResponse
func (client *Client) CardOcrWithContext(ctx context.Context, request *CardOcrRequest, runtime *dara.RuntimeOptions) (_result *CardOcrResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DocType) {
		query["DocType"] = request.DocType
	}

	if !dara.IsNil(request.IdFaceQuality) {
		query["IdFaceQuality"] = request.IdFaceQuality
	}

	if !dara.IsNil(request.IdOcrPictureUrl) {
		query["IdOcrPictureUrl"] = request.IdOcrPictureUrl
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.MerchantUserId) {
		query["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.Ocr) {
		query["Ocr"] = request.Ocr
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.Spoof) {
		query["Spoof"] = request.Spoof
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.IdOcrPictureBase64) {
		body["IdOcrPictureBase64"] = request.IdOcrPictureBase64
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CardOcr"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CardOcrResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the detailed results of an authentication transaction. This operation is part of the SDK integration solution and must be used with the client SDK. Calling this operation alone cannot complete identity verification. (Product solutions: eKYC_PRO, eKYC, eKYC_NDI, FACE_IDU, FACE_VERIFY, FACE_LIVENESS_PRO, and ID_OCR_PRO). Purpose: After client-side authentication is completed, your server calls this operation by using the TransactionId to query the detailed authentication results from Alibaba Cloud. This operation only queries the results and does not trigger or perform verification.
//
// @param request - CheckResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckResultResponse
func (client *Client) CheckResultWithContext(ctx context.Context, request *CheckResultRequest, runtime *dara.RuntimeOptions) (_result *CheckResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ExtraImageControlList) {
		query["ExtraImageControlList"] = request.ExtraImageControlList
	}

	if !dara.IsNil(request.IsReturnImage) {
		query["IsReturnImage"] = request.IsReturnImage
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.ReturnFiveCategorySpoofResult) {
		query["ReturnFiveCategorySpoofResult"] = request.ReturnFiveCategorySpoofResult
	}

	if !dara.IsNil(request.TransactionId) {
		query["TransactionId"] = request.TransactionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CheckResult"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckResultResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the authentication log query.
//
// @param request - CheckVerifyLogRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckVerifyLogResponse
func (client *Client) CheckVerifyLogWithContext(ctx context.Context, request *CheckVerifyLogRequest, runtime *dara.RuntimeOptions) (_result *CheckVerifyLogResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.MerchantBizId) {
		body["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.TransactionId) {
		body["TransactionId"] = request.TransactionId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CheckVerifyLog"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckVerifyLogResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the credential recognition results.
//
// Description:
//
// After you obtain the TransactionId, you can call this operation on the server to retrieve the corresponding authentication results.
//
// @param request - CredentialGetResultIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CredentialGetResultIntlResponse
func (client *Client) CredentialGetResultIntlWithContext(ctx context.Context, request *CredentialGetResultIntlRequest, runtime *dara.RuntimeOptions) (_result *CredentialGetResultIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.TransactionId) {
		query["TransactionId"] = request.TransactionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CredentialGetResultIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CredentialGetResultIntlResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Uploads credential images, such as utility and credit card bills, and uses Qwen-VL to intelligently fetch the billing address and name through this API operation.
//
// Description:
//
// Uses AI technology to detect whether credentials, such as electronic utility and credit card bills, are forged, and extracts key information from the credentials.
//
// @param request - CredentialRecognitionIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CredentialRecognitionIntlResponse
func (client *Client) CredentialRecognitionIntlWithContext(ctx context.Context, request *CredentialRecognitionIntlRequest, runtime *dara.RuntimeOptions) (_result *CredentialRecognitionIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DocType) {
		query["DocType"] = request.DocType
	}

	if !dara.IsNil(request.FileInputType) {
		query["FileInputType"] = request.FileInputType
	}

	if !dara.IsNil(request.FraudCheck) {
		query["FraudCheck"] = request.FraudCheck
	}

	if !dara.IsNil(request.IdQuality) {
		query["IdQuality"] = request.IdQuality
	}

	if !dara.IsNil(request.OcrArea) {
		query["OcrArea"] = request.OcrArea
	}

	if !dara.IsNil(request.OcrTranslation) {
		query["OcrTranslation"] = request.OcrTranslation
	}

	if !dara.IsNil(request.OcrValueStandard) {
		query["OcrValueStandard"] = request.OcrValueStandard
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CheckRuleConfig) {
		body["CheckRuleConfig"] = request.CheckRuleConfig
	}

	if !dara.IsNil(request.CredentialOcrPictureBase64) {
		body["CredentialOcrPictureBase64"] = request.CredentialOcrPictureBase64
	}

	if !dara.IsNil(request.CredentialOcrPictureUrl) {
		body["CredentialOcrPictureUrl"] = request.CredentialOcrPictureUrl
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CredentialRecognitionIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CredentialRecognitionIntlResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Provides an API operation to upload credential images, such as utility bills and credit card statements, and uses Qwen-VL to intelligently fetch the billing address and name.
//
// Description:
//
// Uses AI technology to detect whether credentials, such as electronic utility bills and credit card statements, are forged, and extracts key information from the credentials.
//
// @param request - CredentialRecognitionIntlV2Request
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CredentialRecognitionIntlV2Response
func (client *Client) CredentialRecognitionIntlV2WithContext(ctx context.Context, request *CredentialRecognitionIntlV2Request, runtime *dara.RuntimeOptions) (_result *CredentialRecognitionIntlV2Response, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialOcrPictureFile) {
		query["CredentialOcrPictureFile"] = request.CredentialOcrPictureFile
	}

	if !dara.IsNil(request.DocType) {
		query["DocType"] = request.DocType
	}

	if !dara.IsNil(request.FileInputType) {
		query["FileInputType"] = request.FileInputType
	}

	if !dara.IsNil(request.FraudCheck) {
		query["FraudCheck"] = request.FraudCheck
	}

	if !dara.IsNil(request.IdQuality) {
		query["IdQuality"] = request.IdQuality
	}

	if !dara.IsNil(request.OcrArea) {
		query["OcrArea"] = request.OcrArea
	}

	if !dara.IsNil(request.OcrTranslation) {
		query["OcrTranslation"] = request.OcrTranslation
	}

	if !dara.IsNil(request.OcrValueStandard) {
		query["OcrValueStandard"] = request.OcrValueStandard
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CheckRuleConfig) {
		body["CheckRuleConfig"] = request.CheckRuleConfig
	}

	if !dara.IsNil(request.CredentialOcrPictureBase64) {
		body["CredentialOcrPictureBase64"] = request.CredentialOcrPictureBase64
	}

	if !dara.IsNil(request.CredentialOcrPictureUrl) {
		body["CredentialOcrPictureUrl"] = request.CredentialOcrPictureUrl
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CredentialRecognitionIntlV2"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CredentialRecognitionIntlV2Response{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits credential recognition information.
//
// Description:
//
// Initializes the credential recognition OCR operation to obtain a transactionId.
//
// @param request - CredentialSubmitIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CredentialSubmitIntlResponse
func (client *Client) CredentialSubmitIntlWithContext(ctx context.Context, request *CredentialSubmitIntlRequest, runtime *dara.RuntimeOptions) (_result *CredentialSubmitIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DocType) {
		query["DocType"] = request.DocType
	}

	if !dara.IsNil(request.FileInputType) {
		query["FileInputType"] = request.FileInputType
	}

	if !dara.IsNil(request.FraudCheck) {
		query["FraudCheck"] = request.FraudCheck
	}

	if !dara.IsNil(request.IdQuality) {
		query["IdQuality"] = request.IdQuality
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.OcrArea) {
		query["OcrArea"] = request.OcrArea
	}

	if !dara.IsNil(request.OcrTranslation) {
		query["OcrTranslation"] = request.OcrTranslation
	}

	if !dara.IsNil(request.OcrValueStandard) {
		query["OcrValueStandard"] = request.OcrValueStandard
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.SceneCode) {
		query["SceneCode"] = request.SceneCode
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CheckRuleConfig) {
		body["CheckRuleConfig"] = request.CheckRuleConfig
	}

	if !dara.IsNil(request.CredentialOcrPictureBase64) {
		body["CredentialOcrPictureBase64"] = request.CredentialOcrPictureBase64
	}

	if !dara.IsNil(request.CredentialOcrPictureUrl) {
		body["CredentialOcrPictureUrl"] = request.CredentialOcrPictureUrl
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CredentialSubmitIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CredentialSubmitIntlResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits credential recognition information.
//
// Description:
//
// Initializes the credential recognition OCR operation to obtain a transactionId.
//
// @param request - CredentialSubmitIntlV2Request
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CredentialSubmitIntlV2Response
func (client *Client) CredentialSubmitIntlV2WithContext(ctx context.Context, request *CredentialSubmitIntlV2Request, runtime *dara.RuntimeOptions) (_result *CredentialSubmitIntlV2Response, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialOcrPictureFile) {
		query["CredentialOcrPictureFile"] = request.CredentialOcrPictureFile
	}

	if !dara.IsNil(request.DocType) {
		query["DocType"] = request.DocType
	}

	if !dara.IsNil(request.FileInputType) {
		query["FileInputType"] = request.FileInputType
	}

	if !dara.IsNil(request.FraudCheck) {
		query["FraudCheck"] = request.FraudCheck
	}

	if !dara.IsNil(request.IdQuality) {
		query["IdQuality"] = request.IdQuality
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.OcrArea) {
		query["OcrArea"] = request.OcrArea
	}

	if !dara.IsNil(request.OcrTranslation) {
		query["OcrTranslation"] = request.OcrTranslation
	}

	if !dara.IsNil(request.OcrValueStandard) {
		query["OcrValueStandard"] = request.OcrValueStandard
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.SceneCode) {
		query["SceneCode"] = request.SceneCode
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CheckRuleConfig) {
		body["CheckRuleConfig"] = request.CheckRuleConfig
	}

	if !dara.IsNil(request.CredentialOcrPictureBase64) {
		body["CredentialOcrPictureBase64"] = request.CredentialOcrPictureBase64
	}

	if !dara.IsNil(request.CredentialOcrPictureUrl) {
		body["CredentialOcrPictureUrl"] = request.CredentialOcrPictureUrl
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CredentialSubmitIntlV2"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CredentialSubmitIntlV2Response{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Detects image tampering, forgery, and quality issues in credential images by using large models for the credential verification API operation.
//
// Description:
//
// Submits credential image information to detect image quality, tampering, and forgery, and returns the detection results.
//
// @param request - CredentialVerifyIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CredentialVerifyIntlResponse
func (client *Client) CredentialVerifyIntlWithContext(ctx context.Context, request *CredentialVerifyIntlRequest, runtime *dara.RuntimeOptions) (_result *CredentialVerifyIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CredName) {
		query["CredName"] = request.CredName
	}

	if !dara.IsNil(request.CredType) {
		query["CredType"] = request.CredType
	}

	if !dara.IsNil(request.ImageUrl) {
		query["ImageUrl"] = request.ImageUrl
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ImageFile) {
		body["ImageFile"] = request.ImageFile
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CredentialVerifyIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CredentialVerifyIntlResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Detects deepfake risks in facial images.
//
// Description:
//
// Detects deepfake risks in facial images by using algorithms. It covers risk scenarios such as AI-generated content (AIGC) faces, deepfake face swaps, template faces, and recaptured faces, and outputs risk tags and confidence scores.
//
// @param request - DeepfakeDetectIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeepfakeDetectIntlResponse
func (client *Client) DeepfakeDetectIntlWithContext(ctx context.Context, request *DeepfakeDetectIntlRequest, runtime *dara.RuntimeOptions) (_result *DeepfakeDetectIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FaceInputType) {
		query["FaceInputType"] = request.FaceInputType
	}

	if !dara.IsNil(request.FaceUrl) {
		query["FaceUrl"] = request.FaceUrl
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.SceneCode) {
		query["SceneCode"] = request.SceneCode
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.FaceBase64) {
		body["FaceBase64"] = request.FaceBase64
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeepfakeDetectIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeepfakeDetectIntlResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Provides face deepfake detection capabilities for ID Verification, which can be independently integrated through API operations.
//
// Description:
//
// Uploads a face image and uses algorithms to detect deepfake risks. This operation covers risk scenarios such as AI-generated content (AIGC) faces, deepfake face swaps, template faces, and recaptured faces, and outputs risk tags and confidence scores.
//
// @param request - DeepfakeDetectIntlStreamRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeepfakeDetectIntlStreamResponse
func (client *Client) DeepfakeDetectIntlStreamWithContext(ctx context.Context, request *DeepfakeDetectIntlStreamRequest, runtime *dara.RuntimeOptions) (_result *DeepfakeDetectIntlStreamResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.FaceBase64) {
		body["FaceBase64"] = request.FaceBase64
	}

	if !dara.IsNil(request.FaceFile) {
		body["FaceFile"] = request.FaceFile
	}

	if !dara.IsNil(request.FaceInputType) {
		body["FaceInputType"] = request.FaceInputType
	}

	if !dara.IsNil(request.FaceUrl) {
		body["FaceUrl"] = request.FaceUrl
	}

	if !dara.IsNil(request.MerchantBizId) {
		body["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.ProductCode) {
		body["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.SceneCode) {
		body["SceneCode"] = request.SceneCode
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeepfakeDetectIntlStream"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeepfakeDetectIntlStreamResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a face library.
//
// @param request - DeleteFaceGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteFaceGroupResponse
func (client *Client) DeleteFaceGroupWithContext(ctx context.Context, request *DeleteFaceGroupRequest, runtime *dara.RuntimeOptions) (_result *DeleteFaceGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Id) {
		body["Id"] = request.Id
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteFaceGroup"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteFaceGroupResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes face records.
//
// @param request - DeleteFaceRecordRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteFaceRecordResponse
func (client *Client) DeleteFaceRecordWithContext(ctx context.Context, request *DeleteFaceRecordRequest, runtime *dara.RuntimeOptions) (_result *DeleteFaceRecordResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Id) {
		body["Id"] = request.Id
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteFaceRecord"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteFaceRecordResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a face record.
//
// @param request - DeleteFaceRecordV2Request
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteFaceRecordV2Response
func (client *Client) DeleteFaceRecordV2WithContext(ctx context.Context, request *DeleteFaceRecordV2Request, runtime *dara.RuntimeOptions) (_result *DeleteFaceRecordV2Response, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FaceGroupCode) {
		query["FaceGroupCode"] = request.FaceGroupCode
	}

	if !dara.IsNil(request.MerchantUserId) {
		query["MerchantUserId"] = request.MerchantUserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteFaceRecordV2"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteFaceRecordV2Response{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes data related to user authentication records.
//
// @param request - DeleteVerifyResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteVerifyResultResponse
func (client *Client) DeleteVerifyResultWithContext(ctx context.Context, request *DeleteVerifyResultRequest, runtime *dara.RuntimeOptions) (_result *DeleteVerifyResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DeleteAfterQuery) {
		query["DeleteAfterQuery"] = request.DeleteAfterQuery
	}

	if !dara.IsNil(request.DeleteType) {
		query["DeleteType"] = request.DeleteType
	}

	if !dara.IsNil(request.TransactionId) {
		query["TransactionId"] = request.TransactionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteVerifyResult"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteVerifyResultResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs server-side OCR for ID cards and certificates.
//
// @param request - DocOcrRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DocOcrResponse
func (client *Client) DocOcrWithContext(ctx context.Context, request *DocOcrRequest, runtime *dara.RuntimeOptions) (_result *DocOcrResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CardSide) {
		query["CardSide"] = request.CardSide
	}

	if !dara.IsNil(request.DocType) {
		query["DocType"] = request.DocType
	}

	if !dara.IsNil(request.IdFaceQuality) {
		query["IdFaceQuality"] = request.IdFaceQuality
	}

	if !dara.IsNil(request.IdOcrPictureUrl) {
		query["IdOcrPictureUrl"] = request.IdOcrPictureUrl
	}

	if !dara.IsNil(request.IdThreshold) {
		query["IdThreshold"] = request.IdThreshold
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.MerchantUserId) {
		query["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.Ocr) {
		query["Ocr"] = request.Ocr
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.Spoof) {
		query["Spoof"] = request.Spoof
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.IdOcrPictureBase64) {
		body["IdOcrPictureBase64"] = request.IdOcrPictureBase64
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DocOcr"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DocOcrResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Recognizes global identity documents by using OCR.
//
// @param request - DocOcrMaxRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DocOcrMaxResponse
func (client *Client) DocOcrMaxWithContext(ctx context.Context, request *DocOcrMaxRequest, runtime *dara.RuntimeOptions) (_result *DocOcrMaxResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OcrValueStandard) {
		query["OcrValueStandard"] = request.OcrValueStandard
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Authorize) {
		body["Authorize"] = request.Authorize
	}

	if !dara.IsNil(request.DocPage) {
		body["DocPage"] = request.DocPage
	}

	if !dara.IsNil(request.DocType) {
		body["DocType"] = request.DocType
	}

	if !dara.IsNil(request.IdOcrPictureBase64) {
		body["IdOcrPictureBase64"] = request.IdOcrPictureBase64
	}

	if !dara.IsNil(request.IdOcrPictureUrl) {
		body["IdOcrPictureUrl"] = request.IdOcrPictureUrl
	}

	if !dara.IsNil(request.IdSpoof) {
		body["IdSpoof"] = request.IdSpoof
	}

	if !dara.IsNil(request.IdThreshold) {
		body["IdThreshold"] = request.IdThreshold
	}

	if !dara.IsNil(request.MerchantBizId) {
		body["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.MerchantUserId) {
		body["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.OcrModel) {
		body["OcrModel"] = request.OcrModel
	}

	if !dara.IsNil(request.ProductCode) {
		body["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.Prompt) {
		body["Prompt"] = request.Prompt
	}

	if !dara.IsNil(request.SceneCode) {
		body["SceneCode"] = request.SceneCode
	}

	if !dara.IsNil(request.Spoof) {
		body["Spoof"] = request.Spoof
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DocOcrMax"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DocOcrMaxResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Recognizes global ID documents by using OCR.
//
// @param request - DocOcrMaxV2Request
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DocOcrMaxV2Response
func (client *Client) DocOcrMaxV2WithContext(ctx context.Context, request *DocOcrMaxV2Request, runtime *dara.RuntimeOptions) (_result *DocOcrMaxV2Response, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OcrValueStandard) {
		query["OcrValueStandard"] = request.OcrValueStandard
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Authorize) {
		body["Authorize"] = request.Authorize
	}

	if !dara.IsNil(request.DocPage) {
		body["DocPage"] = request.DocPage
	}

	if !dara.IsNil(request.DocType) {
		body["DocType"] = request.DocType
	}

	if !dara.IsNil(request.IdOcrPictureBase64) {
		body["IdOcrPictureBase64"] = request.IdOcrPictureBase64
	}

	if !dara.IsNil(request.IdOcrPictureFile) {
		body["IdOcrPictureFile"] = request.IdOcrPictureFile
	}

	if !dara.IsNil(request.IdOcrPictureUrl) {
		body["IdOcrPictureUrl"] = request.IdOcrPictureUrl
	}

	if !dara.IsNil(request.IdSpoof) {
		body["IdSpoof"] = request.IdSpoof
	}

	if !dara.IsNil(request.IdThreshold) {
		body["IdThreshold"] = request.IdThreshold
	}

	if !dara.IsNil(request.MerchantBizId) {
		body["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.MerchantUserId) {
		body["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.OcrModel) {
		body["OcrModel"] = request.OcrModel
	}

	if !dara.IsNil(request.ProductCode) {
		body["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.SceneCode) {
		body["SceneCode"] = request.SceneCode
	}

	if !dara.IsNil(request.SceneId) {
		body["SceneId"] = request.SceneId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DocOcrMaxV2"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DocOcrMaxV2Response{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs server-side optical character recognition (OCR) on ID cards.
//
// @param request - DocOcrV2Request
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DocOcrV2Response
func (client *Client) DocOcrV2WithContext(ctx context.Context, request *DocOcrV2Request, runtime *dara.RuntimeOptions) (_result *DocOcrV2Response, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CardSide) {
		query["CardSide"] = request.CardSide
	}

	if !dara.IsNil(request.DocType) {
		query["DocType"] = request.DocType
	}

	if !dara.IsNil(request.IdFaceQuality) {
		query["IdFaceQuality"] = request.IdFaceQuality
	}

	if !dara.IsNil(request.IdOcrPictureUrl) {
		query["IdOcrPictureUrl"] = request.IdOcrPictureUrl
	}

	if !dara.IsNil(request.IdThreshold) {
		query["IdThreshold"] = request.IdThreshold
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.MerchantUserId) {
		query["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.Ocr) {
		query["Ocr"] = request.Ocr
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.Spoof) {
		query["Spoof"] = request.Spoof
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.IdOcrPictureBase64) {
		body["IdOcrPictureBase64"] = request.IdOcrPictureBase64
	}

	if !dara.IsNil(request.IdOcrPictureFile) {
		body["IdOcrPictureFile"] = request.IdOcrPictureFile
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DocOcrV2"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DocOcrV2Response{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Downloads a verification task.
//
// @param request - DownloadVerifyRecordIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DownloadVerifyRecordIntlResponse
func (client *Client) DownloadVerifyRecordIntlWithContext(ctx context.Context, request *DownloadVerifyRecordIntlRequest, runtime *dara.RuntimeOptions) (_result *DownloadVerifyRecordIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BizType) {
		query["BizType"] = request.BizType
	}

	if !dara.IsNil(request.Code) {
		query["Code"] = request.Code
	}

	if !dara.IsNil(request.DownloadMode) {
		query["DownloadMode"] = request.DownloadMode
	}

	if !dara.IsNil(request.Param) {
		query["Param"] = request.Param
	}

	if !dara.IsNil(request.ProductType) {
		query["ProductType"] = request.ProductType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DownloadVerifyRecordIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DownloadVerifyRecordIntlResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs server-side eKYC authentication.
//
// Description:
//
// Submits the portrait-side photo of an ID document and a face photo to synchronously perform ID OCR recognition, ID quality and anti-spoofing checks, passive liveness detection, and face comparison on the server. This operation also supports optional verification against authoritative data sources and returns the authentication result in a single response. No SDK or H5 page integration is required.
//
// @param request - EkycMinVerifyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EkycMinVerifyResponse
func (client *Client) EkycMinVerifyWithContext(ctx context.Context, request *EkycMinVerifyRequest, runtime *dara.RuntimeOptions) (_result *EkycMinVerifyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AuthorizationTime) {
		body["AuthorizationTime"] = request.AuthorizationTime
	}

	if !dara.IsNil(request.Authorize) {
		body["Authorize"] = request.Authorize
	}

	if !dara.IsNil(request.DocType) {
		body["DocType"] = request.DocType
	}

	if !dara.IsNil(request.Email) {
		body["Email"] = request.Email
	}

	if !dara.IsNil(request.FaceAttributeCheck) {
		body["FaceAttributeCheck"] = request.FaceAttributeCheck
	}

	if !dara.IsNil(request.FacePicture) {
		body["FacePicture"] = request.FacePicture
	}

	if !dara.IsNil(request.FacePictureFile) {
		body["FacePictureFile"] = request.FacePictureFile
	}

	if !dara.IsNil(request.FacePictureUrl) {
		body["FacePictureUrl"] = request.FacePictureUrl
	}

	if !dara.IsNil(request.FaceQualityCheck) {
		body["FaceQualityCheck"] = request.FaceQualityCheck
	}

	if !dara.IsNil(request.IdOcrPicture) {
		body["IdOcrPicture"] = request.IdOcrPicture
	}

	if !dara.IsNil(request.IdOcrPictureFile) {
		body["IdOcrPictureFile"] = request.IdOcrPictureFile
	}

	if !dara.IsNil(request.IdOcrPictureUrl) {
		body["IdOcrPictureUrl"] = request.IdOcrPictureUrl
	}

	if !dara.IsNil(request.IdSpoof) {
		body["IdSpoof"] = request.IdSpoof
	}

	if !dara.IsNil(request.IdThreshold) {
		body["IdThreshold"] = request.IdThreshold
	}

	if !dara.IsNil(request.MerchantUserId) {
		body["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.Mobile) {
		body["Mobile"] = request.Mobile
	}

	if !dara.IsNil(request.OcrValueStandard) {
		body["OcrValueStandard"] = request.OcrValueStandard
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EkycMinVerify"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EkycMinVerifyResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Provides a server-side-only API for the eKYC solution.
//
// @param request - EkycVerifyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EkycVerifyResponse
func (client *Client) EkycVerifyWithContext(ctx context.Context, request *EkycVerifyRequest, runtime *dara.RuntimeOptions) (_result *EkycVerifyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Authorize) {
		query["Authorize"] = request.Authorize
	}

	if !dara.IsNil(request.Crop) {
		query["Crop"] = request.Crop
	}

	if !dara.IsNil(request.DocName) {
		query["DocName"] = request.DocName
	}

	if !dara.IsNil(request.DocNo) {
		query["DocNo"] = request.DocNo
	}

	if !dara.IsNil(request.DocType) {
		query["DocType"] = request.DocType
	}

	if !dara.IsNil(request.FacePictureUrl) {
		query["FacePictureUrl"] = request.FacePictureUrl
	}

	if !dara.IsNil(request.FaceQualityCheck) {
		query["FaceQualityCheck"] = request.FaceQualityCheck
	}

	if !dara.IsNil(request.IdOcrPictureUrl) {
		query["IdOcrPictureUrl"] = request.IdOcrPictureUrl
	}

	if !dara.IsNil(request.IdSpoof) {
		query["IdSpoof"] = request.IdSpoof
	}

	if !dara.IsNil(request.IdThreshold) {
		query["IdThreshold"] = request.IdThreshold
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.MerchantUserId) {
		query["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.FacePictureBase64) {
		body["FacePictureBase64"] = request.FacePictureBase64
	}

	if !dara.IsNil(request.IdOcrPictureBase64) {
		body["IdOcrPictureBase64"] = request.IdOcrPictureBase64
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EkycVerify"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EkycVerifyResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Provides a server-side API for the eKYC solution.
//
// @param request - EkycVerifyV2Request
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EkycVerifyV2Response
func (client *Client) EkycVerifyV2WithContext(ctx context.Context, request *EkycVerifyV2Request, runtime *dara.RuntimeOptions) (_result *EkycVerifyV2Response, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Authorize) {
		query["Authorize"] = request.Authorize
	}

	if !dara.IsNil(request.Crop) {
		query["Crop"] = request.Crop
	}

	if !dara.IsNil(request.DocName) {
		query["DocName"] = request.DocName
	}

	if !dara.IsNil(request.DocNo) {
		query["DocNo"] = request.DocNo
	}

	if !dara.IsNil(request.DocType) {
		query["DocType"] = request.DocType
	}

	if !dara.IsNil(request.FacePictureUrl) {
		query["FacePictureUrl"] = request.FacePictureUrl
	}

	if !dara.IsNil(request.FaceQualityCheck) {
		query["FaceQualityCheck"] = request.FaceQualityCheck
	}

	if !dara.IsNil(request.IdOcrPictureUrl) {
		query["IdOcrPictureUrl"] = request.IdOcrPictureUrl
	}

	if !dara.IsNil(request.IdSpoof) {
		query["IdSpoof"] = request.IdSpoof
	}

	if !dara.IsNil(request.IdThreshold) {
		query["IdThreshold"] = request.IdThreshold
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.MerchantUserId) {
		query["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.FacePictureBase64) {
		body["FacePictureBase64"] = request.FacePictureBase64
	}

	if !dara.IsNil(request.FacePictureFile) {
		body["FacePictureFile"] = request.FacePictureFile
	}

	if !dara.IsNil(request.IdOcrPictureBase64) {
		body["IdOcrPictureBase64"] = request.IdOcrPictureBase64
	}

	if !dara.IsNil(request.IdOcrPictureFile) {
		body["IdOcrPictureFile"] = request.IdOcrPictureFile
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EkycVerifyV2"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EkycVerifyV2Response{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Checks face attributes.
//
// Description:
//
// Accepts a face image and returns the attribute fields of the primary face. The primary face is the one closest to the camera, with the largest facial area, and clearly visible.
//
// @param request - FaceAttributeCheckRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FaceAttributeCheckResponse
func (client *Client) FaceAttributeCheckWithContext(ctx context.Context, request *FaceAttributeCheckRequest, runtime *dara.RuntimeOptions) (_result *FaceAttributeCheckResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.MerchantUserId) {
		body["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.SourceFacePicture) {
		body["SourceFacePicture"] = request.SourceFacePicture
	}

	if !dara.IsNil(request.SourceFacePictureFile) {
		body["SourceFacePictureFile"] = request.SourceFacePictureFile
	}

	if !dara.IsNil(request.SourceFacePictureUrl) {
		body["SourceFacePictureUrl"] = request.SourceFacePictureUrl
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FaceAttributeCheck"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &FaceAttributeCheckResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Compares and verifies two input face images by using face recognition technology, and returns the face comparison result and similarity score.
//
// @param request - FaceCompareRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FaceCompareResponse
func (client *Client) FaceCompareWithContext(ctx context.Context, request *FaceCompareRequest, runtime *dara.RuntimeOptions) (_result *FaceCompareResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FacePictureQualityCheck) {
		query["FacePictureQualityCheck"] = request.FacePictureQualityCheck
	}

	if !dara.IsNil(request.FaceQualityCheck) {
		query["FaceQualityCheck"] = request.FaceQualityCheck
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.SourceFacePictureUrl) {
		query["SourceFacePictureUrl"] = request.SourceFacePictureUrl
	}

	if !dara.IsNil(request.TargetFacePictureUrl) {
		query["TargetFacePictureUrl"] = request.TargetFacePictureUrl
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.SourceFacePicture) {
		body["SourceFacePicture"] = request.SourceFacePicture
	}

	if !dara.IsNil(request.TargetFacePicture) {
		body["TargetFacePicture"] = request.TargetFacePicture
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FaceCompare"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &FaceCompareResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Compares and verifies two input face images by using face recognition technology, and returns the face comparison result and similarity score.
//
// @param request - FaceCompareV2Request
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FaceCompareV2Response
func (client *Client) FaceCompareV2WithContext(ctx context.Context, request *FaceCompareV2Request, runtime *dara.RuntimeOptions) (_result *FaceCompareV2Response, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FacePictureQualityCheck) {
		query["FacePictureQualityCheck"] = request.FacePictureQualityCheck
	}

	if !dara.IsNil(request.FaceQualityCheck) {
		query["FaceQualityCheck"] = request.FaceQualityCheck
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.SceneId) {
		query["SceneId"] = request.SceneId
	}

	if !dara.IsNil(request.SourceFacePictureUrl) {
		query["SourceFacePictureUrl"] = request.SourceFacePictureUrl
	}

	if !dara.IsNil(request.TargetFacePictureUrl) {
		query["TargetFacePictureUrl"] = request.TargetFacePictureUrl
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.SourceFacePicture) {
		body["SourceFacePicture"] = request.SourceFacePicture
	}

	if !dara.IsNil(request.SourceFacePictureFile) {
		body["SourceFacePictureFile"] = request.SourceFacePictureFile
	}

	if !dara.IsNil(request.TargetFacePicture) {
		body["TargetFacePicture"] = request.TargetFacePicture
	}

	if !dara.IsNil(request.TargetFacePictureFile) {
		body["TargetFacePictureFile"] = request.TargetFacePictureFile
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FaceCompareV2"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &FaceCompareV2Response{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a cross-comparison of faces.
//
// @param request - FaceCrossCompareIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FaceCrossCompareIntlResponse
func (client *Client) FaceCrossCompareIntlWithContext(ctx context.Context, request *FaceCrossCompareIntlRequest, runtime *dara.RuntimeOptions) (_result *FaceCrossCompareIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CompareModel) {
		query["CompareModel"] = request.CompareModel
	}

	if !dara.IsNil(request.FaceVerifyThreshold) {
		query["FaceVerifyThreshold"] = request.FaceVerifyThreshold
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.SceneCode) {
		query["SceneCode"] = request.SceneCode
	}

	if !dara.IsNil(request.SourceAFacePictureUrl) {
		query["SourceAFacePictureUrl"] = request.SourceAFacePictureUrl
	}

	if !dara.IsNil(request.SourceBFacePictureUrl) {
		query["SourceBFacePictureUrl"] = request.SourceBFacePictureUrl
	}

	if !dara.IsNil(request.SourceCFacePictureUrl) {
		query["SourceCFacePictureUrl"] = request.SourceCFacePictureUrl
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.SourceAFacePicture) {
		body["SourceAFacePicture"] = request.SourceAFacePicture
	}

	if !dara.IsNil(request.SourceBFacePicture) {
		body["SourceBFacePicture"] = request.SourceBFacePicture
	}

	if !dara.IsNil(request.SourceCFacePicture) {
		body["SourceCFacePicture"] = request.SourceCFacePicture
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FaceCrossCompareIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &FaceCrossCompareIntlResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Detects duplicate faces in scenarios where SDK integration is unavailable. This operation uses the API to pass face images and provides the following capabilities: verifying whether the user is a real person, comparing the face with a retained face for identity verification, searching a face library to check for existence, and automatically registering the face to a specified face library after successful verification.
//
// @param request - FaceDuplicationCheckIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FaceDuplicationCheckIntlResponse
func (client *Client) FaceDuplicationCheckIntlWithContext(ctx context.Context, request *FaceDuplicationCheckIntlRequest, runtime *dara.RuntimeOptions) (_result *FaceDuplicationCheckIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AutoRegistration) {
		body["AutoRegistration"] = request.AutoRegistration
	}

	if !dara.IsNil(request.FaceAttributeCheck) {
		body["FaceAttributeCheck"] = request.FaceAttributeCheck
	}

	if !dara.IsNil(request.FaceGroupCodes) {
		body["FaceGroupCodes"] = request.FaceGroupCodes
	}

	if !dara.IsNil(request.FaceQualityCheck) {
		body["FaceQualityCheck"] = request.FaceQualityCheck
	}

	if !dara.IsNil(request.FaceRegisterGroupCode) {
		body["FaceRegisterGroupCode"] = request.FaceRegisterGroupCode
	}

	if !dara.IsNil(request.FaceVerifyThreshold) {
		body["FaceVerifyThreshold"] = request.FaceVerifyThreshold
	}

	if !dara.IsNil(request.Liveness) {
		body["Liveness"] = request.Liveness
	}

	if !dara.IsNil(request.MerchantBizId) {
		body["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.MerchantUserId) {
		body["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.ReturnFaces) {
		body["ReturnFaces"] = request.ReturnFaces
	}

	if !dara.IsNil(request.SaveFacePicture) {
		body["SaveFacePicture"] = request.SaveFacePicture
	}

	if !dara.IsNil(request.SceneCode) {
		body["SceneCode"] = request.SceneCode
	}

	if !dara.IsNil(request.SceneId) {
		body["SceneId"] = request.SceneId
	}

	if !dara.IsNil(request.SourceFacePicture) {
		body["SourceFacePicture"] = request.SourceFacePicture
	}

	if !dara.IsNil(request.SourceFacePictureUrl) {
		body["SourceFacePictureUrl"] = request.SourceFacePictureUrl
	}

	if !dara.IsNil(request.TargetFacePicture) {
		body["TargetFacePicture"] = request.TargetFacePicture
	}

	if !dara.IsNil(request.TargetFacePictureUrl) {
		body["TargetFacePictureUrl"] = request.TargetFacePictureUrl
	}

	if !dara.IsNil(request.UpdateFaceIfUserExists) {
		body["UpdateFaceIfUserExists"] = request.UpdateFaceIfUserExists
	}

	if !dara.IsNil(request.VerifyModel) {
		body["VerifyModel"] = request.VerifyModel
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FaceDuplicationCheckIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &FaceDuplicationCheckIntlResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Calls the server-side API of Face Guard International.
//
// @param request - FaceGuardRiskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FaceGuardRiskResponse
func (client *Client) FaceGuardRiskWithContext(ctx context.Context, request *FaceGuardRiskRequest, runtime *dara.RuntimeOptions) (_result *FaceGuardRiskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BizId) {
		query["BizId"] = request.BizId
	}

	if !dara.IsNil(request.DeviceToken) {
		query["DeviceToken"] = request.DeviceToken
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FaceGuardRisk"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &FaceGuardRiskResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs server-side passive liveness detection.
//
// @param request - FaceLivenessRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FaceLivenessResponse
func (client *Client) FaceLivenessWithContext(ctx context.Context, request *FaceLivenessRequest, runtime *dara.RuntimeOptions) (_result *FaceLivenessResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Crop) {
		query["Crop"] = request.Crop
	}

	if !dara.IsNil(request.FaceAttributeCheck) {
		query["FaceAttributeCheck"] = request.FaceAttributeCheck
	}

	if !dara.IsNil(request.FacePictureUrl) {
		query["FacePictureUrl"] = request.FacePictureUrl
	}

	if !dara.IsNil(request.FaceQuality) {
		query["FaceQuality"] = request.FaceQuality
	}

	if !dara.IsNil(request.FaceQualityCheck) {
		query["FaceQualityCheck"] = request.FaceQualityCheck
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.MerchantUserId) {
		query["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.Occlusion) {
		query["Occlusion"] = request.Occlusion
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.FacePictureBase64) {
		body["FacePictureBase64"] = request.FacePictureBase64
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FaceLiveness"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &FaceLivenessResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs liveness detection on a pre-captured face image passed through an API operation, and uses the Qwen-VL large model to detect forgery risks and determine whether the face belongs to a real person.
//
// Description:
//
// Calls the FaceLivenessV2 operation to perform liveness detection on a face image.
//
// @param request - FaceLivenessV2Request
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FaceLivenessV2Response
func (client *Client) FaceLivenessV2WithContext(ctx context.Context, request *FaceLivenessV2Request, runtime *dara.RuntimeOptions) (_result *FaceLivenessV2Response, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FaceAttributeCheck) {
		query["FaceAttributeCheck"] = request.FaceAttributeCheck
	}

	if !dara.IsNil(request.FacePictureFile) {
		query["FacePictureFile"] = request.FacePictureFile
	}

	if !dara.IsNil(request.FacePictureUrl) {
		query["FacePictureUrl"] = request.FacePictureUrl
	}

	if !dara.IsNil(request.FaceQualityCheck) {
		query["FaceQualityCheck"] = request.FaceQualityCheck
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.MerchantUserId) {
		query["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.SceneId) {
		query["SceneId"] = request.SceneId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.FacePictureBase64) {
		body["FacePictureBase64"] = request.FacePictureBase64
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FaceLivenessV2"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &FaceLivenessV2Response{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Checks the quality of a face image.
//
// Description:
//
// Submits a face image and returns a quality score and a pass or fail result.
//
// @param request - FaceQualityCheckRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FaceQualityCheckResponse
func (client *Client) FaceQualityCheckWithContext(ctx context.Context, request *FaceQualityCheckRequest, runtime *dara.RuntimeOptions) (_result *FaceQualityCheckResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.MerchantUserId) {
		body["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.SourceFacePicture) {
		body["SourceFacePicture"] = request.SourceFacePicture
	}

	if !dara.IsNil(request.SourceFacePictureFile) {
		body["SourceFacePictureFile"] = request.SourceFacePictureFile
	}

	if !dara.IsNil(request.SourceFacePictureUrl) {
		body["SourceFacePictureUrl"] = request.SourceFacePictureUrl
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FaceQualityCheck"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &FaceQualityCheckResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Searches for a face.
//
// Description:
//
// Submits a face image to perform a 1:N search in a specified face library and checks whether the person already exists.
//
// @param request - FaceSearchRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FaceSearchResponse
func (client *Client) FaceSearchWithContext(ctx context.Context, request *FaceSearchRequest, runtime *dara.RuntimeOptions) (_result *FaceSearchResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.FaceGroupCodes) {
		body["FaceGroupCodes"] = request.FaceGroupCodes
	}

	if !dara.IsNil(request.FaceQualityCheck) {
		body["FaceQualityCheck"] = request.FaceQualityCheck
	}

	if !dara.IsNil(request.MerchantUserId) {
		body["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.ReturnFaces) {
		body["ReturnFaces"] = request.ReturnFaces
	}

	if !dara.IsNil(request.SourceFacePicture) {
		body["SourceFacePicture"] = request.SourceFacePicture
	}

	if !dara.IsNil(request.SourceFacePictureFile) {
		body["SourceFacePictureFile"] = request.SourceFacePictureFile
	}

	if !dara.IsNil(request.SourceFacePictureUrl) {
		body["SourceFacePictureUrl"] = request.SourceFacePictureUrl
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FaceSearch"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &FaceSearchResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Detects real faces by using pre-obtained face images passed through the API operation. The algorithm primarily identifies basic render liveness attacks such as screen recaptures and printed photos, and supports face comparison to authenticate whether two images belong to the same person.
//
// Description:
//
// Calls the FaceVerifyIntl API operation to perform liveness detection on face images.
//
// @param request - FaceVerifyIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FaceVerifyIntlResponse
func (client *Client) FaceVerifyIntlWithContext(ctx context.Context, request *FaceVerifyIntlRequest, runtime *dara.RuntimeOptions) (_result *FaceVerifyIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AutoRegistration) {
		query["AutoRegistration"] = request.AutoRegistration
	}

	if !dara.IsNil(request.FaceAttributeCheck) {
		query["FaceAttributeCheck"] = request.FaceAttributeCheck
	}

	if !dara.IsNil(request.FaceGroupCodes) {
		query["FaceGroupCodes"] = request.FaceGroupCodes
	}

	if !dara.IsNil(request.FaceQualityCheck) {
		query["FaceQualityCheck"] = request.FaceQualityCheck
	}

	if !dara.IsNil(request.FaceRegisterGroupCode) {
		query["FaceRegisterGroupCode"] = request.FaceRegisterGroupCode
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.MerchantUserId) {
		query["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.ReturnFaces) {
		query["ReturnFaces"] = request.ReturnFaces
	}

	if !dara.IsNil(request.SceneId) {
		query["SceneId"] = request.SceneId
	}

	if !dara.IsNil(request.SourceFacePictureFile) {
		query["SourceFacePictureFile"] = request.SourceFacePictureFile
	}

	if !dara.IsNil(request.SourceFacePictureUrl) {
		query["SourceFacePictureUrl"] = request.SourceFacePictureUrl
	}

	if !dara.IsNil(request.TargetFacePictureFile) {
		query["TargetFacePictureFile"] = request.TargetFacePictureFile
	}

	if !dara.IsNil(request.TargetFacePictureUrl) {
		query["TargetFacePictureUrl"] = request.TargetFacePictureUrl
	}

	if !dara.IsNil(request.UpdateFaceIfUserExists) {
		query["UpdateFaceIfUserExists"] = request.UpdateFaceIfUserExists
	}

	if !dara.IsNil(request.VerifyModel) {
		query["VerifyModel"] = request.VerifyModel
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.SourceFacePicture) {
		body["SourceFacePicture"] = request.SourceFacePicture
	}

	if !dara.IsNil(request.TargetFacePicture) {
		body["TargetFacePicture"] = request.TargetFacePicture
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FaceVerifyIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &FaceVerifyIntlResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Deprecated: OpenAPI FraudResultCallBack is deprecated
//
// Summary:
//
// Calls the eKYC global anti-spoofing callback operation.
//
// @param request - FraudResultCallBackRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FraudResultCallBackResponse
func (client *Client) FraudResultCallBackWithContext(ctx context.Context, request *FraudResultCallBackRequest, runtime *dara.RuntimeOptions) (_result *FraudResultCallBackResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CertifyId) {
		query["CertifyId"] = request.CertifyId
	}

	if !dara.IsNil(request.ExtParams) {
		query["ExtParams"] = request.ExtParams
	}

	if !dara.IsNil(request.ResultCode) {
		query["ResultCode"] = request.ResultCode
	}

	if !dara.IsNil(request.VerifyDeployEnv) {
		query["VerifyDeployEnv"] = request.VerifyDeployEnv
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FraudResultCallBack"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &FraudResultCallBackResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Verifies the validity period of the two identity elements.
//
// @param request - Id2MetaPeriodVerifyIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return Id2MetaPeriodVerifyIntlResponse
func (client *Client) Id2MetaPeriodVerifyIntlWithContext(ctx context.Context, request *Id2MetaPeriodVerifyIntlRequest, runtime *dara.RuntimeOptions) (_result *Id2MetaPeriodVerifyIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DocName) {
		body["DocName"] = request.DocName
	}

	if !dara.IsNil(request.DocNo) {
		body["DocNo"] = request.DocNo
	}

	if !dara.IsNil(request.DocType) {
		body["DocType"] = request.DocType
	}

	if !dara.IsNil(request.MerchantBizId) {
		body["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.MerchantUserId) {
		body["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.ProductCode) {
		body["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.SceneCode) {
		body["SceneCode"] = request.SceneCode
	}

	if !dara.IsNil(request.ValidityEndDate) {
		body["ValidityEndDate"] = request.ValidityEndDate
	}

	if !dara.IsNil(request.ValidityStartDate) {
		body["ValidityStartDate"] = request.ValidityStartDate
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("Id2MetaPeriodVerifyIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &Id2MetaPeriodVerifyIntlResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Verifies the authenticity and consistency of a name and an ID card number through an authoritative data source.
//
// @param request - Id2MetaVerifyIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return Id2MetaVerifyIntlResponse
func (client *Client) Id2MetaVerifyIntlWithContext(ctx context.Context, request *Id2MetaVerifyIntlRequest, runtime *dara.RuntimeOptions) (_result *Id2MetaVerifyIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IdentifyNum) {
		query["IdentifyNum"] = request.IdentifyNum
	}

	if !dara.IsNil(request.ParamType) {
		query["ParamType"] = request.ParamType
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.UserName) {
		query["UserName"] = request.UserName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("Id2MetaVerifyIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &Id2MetaVerifyIntlResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Verifies the identity of Indonesian users by directly calling the authoritative source API in independent business scenarios.
//
// @param request - IdnAuthorityVerifyIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return IdnAuthorityVerifyIntlResponse
func (client *Client) IdnAuthorityVerifyIntlWithContext(ctx context.Context, request *IdnAuthorityVerifyIntlRequest, runtime *dara.RuntimeOptions) (_result *IdnAuthorityVerifyIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BirthDate) {
		query["BirthDate"] = request.BirthDate
	}

	if !dara.IsNil(request.Email) {
		query["Email"] = request.Email
	}

	if !dara.IsNil(request.FullName) {
		query["FullName"] = request.FullName
	}

	if !dara.IsNil(request.IdNumber) {
		query["IdNumber"] = request.IdNumber
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.MerchantUserId) {
		query["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.Mobile) {
		query["Mobile"] = request.Mobile
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.SceneCode) {
		query["SceneCode"] = request.SceneCode
	}

	if !dara.IsNil(request.SourceFacePictureFile) {
		query["SourceFacePictureFile"] = request.SourceFacePictureFile
	}

	if !dara.IsNil(request.SourceFacePictureUrl) {
		query["SourceFacePictureUrl"] = request.SourceFacePictureUrl
	}

	if !dara.IsNil(request.Timestamp) {
		query["Timestamp"] = request.Timestamp
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.SourceFacePicture) {
		body["SourceFacePicture"] = request.SourceFacePicture
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("IdnAuthorityVerifyIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &IdnAuthorityVerifyIntlResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Initializes the authentication process.
//
// @param tmpReq - InitializeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return InitializeResponse
func (client *Client) InitializeWithContext(ctx context.Context, tmpReq *InitializeRequest, runtime *dara.RuntimeOptions) (_result *InitializeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &InitializeShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.DocPageConfig) {
		request.DocPageConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DocPageConfig, dara.String("DocPageConfig"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppQualityCheck) {
		query["AppQualityCheck"] = request.AppQualityCheck
	}

	if !dara.IsNil(request.Authorize) {
		query["Authorize"] = request.Authorize
	}

	if !dara.IsNil(request.AutoDocPageConfig) {
		query["AutoDocPageConfig"] = request.AutoDocPageConfig
	}

	if !dara.IsNil(request.AutoRegistration) {
		query["AutoRegistration"] = request.AutoRegistration
	}

	if !dara.IsNil(request.CallbackToken) {
		query["CallbackToken"] = request.CallbackToken
	}

	if !dara.IsNil(request.CallbackUrl) {
		query["CallbackUrl"] = request.CallbackUrl
	}

	if !dara.IsNil(request.ChameleonFrameEnable) {
		query["ChameleonFrameEnable"] = request.ChameleonFrameEnable
	}

	if !dara.IsNil(request.Crop) {
		query["Crop"] = request.Crop
	}

	if !dara.IsNil(request.DateOfBirth) {
		query["DateOfBirth"] = request.DateOfBirth
	}

	if !dara.IsNil(request.DateOfExpiry) {
		query["DateOfExpiry"] = request.DateOfExpiry
	}

	if !dara.IsNil(request.DocName) {
		query["DocName"] = request.DocName
	}

	if !dara.IsNil(request.DocNo) {
		query["DocNo"] = request.DocNo
	}

	if !dara.IsNil(request.DocPageConfigShrink) {
		query["DocPageConfig"] = request.DocPageConfigShrink
	}

	if !dara.IsNil(request.DocScanMode) {
		query["DocScanMode"] = request.DocScanMode
	}

	if !dara.IsNil(request.DocType) {
		query["DocType"] = request.DocType
	}

	if !dara.IsNil(request.DocVideo) {
		query["DocVideo"] = request.DocVideo
	}

	if !dara.IsNil(request.DocumentNumber) {
		query["DocumentNumber"] = request.DocumentNumber
	}

	if !dara.IsNil(request.EditOcrResult) {
		query["EditOcrResult"] = request.EditOcrResult
	}

	if !dara.IsNil(request.Email) {
		query["Email"] = request.Email
	}

	if !dara.IsNil(request.ExperienceCode) {
		query["ExperienceCode"] = request.ExperienceCode
	}

	if !dara.IsNil(request.FaceAttributeCheck) {
		query["FaceAttributeCheck"] = request.FaceAttributeCheck
	}

	if !dara.IsNil(request.FaceGroupCodes) {
		query["FaceGroupCodes"] = request.FaceGroupCodes
	}

	if !dara.IsNil(request.FacePictureUrl) {
		query["FacePictureUrl"] = request.FacePictureUrl
	}

	if !dara.IsNil(request.FaceRegisterGroupCode) {
		query["FaceRegisterGroupCode"] = request.FaceRegisterGroupCode
	}

	if !dara.IsNil(request.FaceVerifyThreshold) {
		query["FaceVerifyThreshold"] = request.FaceVerifyThreshold
	}

	if !dara.IsNil(request.IdFaceQuality) {
		query["IdFaceQuality"] = request.IdFaceQuality
	}

	if !dara.IsNil(request.IdSpoof) {
		query["IdSpoof"] = request.IdSpoof
	}

	if !dara.IsNil(request.IdThreshold) {
		query["IdThreshold"] = request.IdThreshold
	}

	if !dara.IsNil(request.IsForceFaceCentered) {
		query["IsForceFaceCentered"] = request.IsForceFaceCentered
	}

	if !dara.IsNil(request.LanguageConfig) {
		query["LanguageConfig"] = request.LanguageConfig
	}

	if !dara.IsNil(request.MRTDInput) {
		query["MRTDInput"] = request.MRTDInput
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.MerchantUserId) {
		query["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.MetaInfo) {
		query["MetaInfo"] = request.MetaInfo
	}

	if !dara.IsNil(request.Mobile) {
		query["Mobile"] = request.Mobile
	}

	if !dara.IsNil(request.Model) {
		query["Model"] = request.Model
	}

	if !dara.IsNil(request.NeedMultiFaceCheck) {
		query["NeedMultiFaceCheck"] = request.NeedMultiFaceCheck
	}

	if !dara.IsNil(request.Ocr) {
		query["Ocr"] = request.Ocr
	}

	if !dara.IsNil(request.OcrValueStandard) {
		query["OcrValueStandard"] = request.OcrValueStandard
	}

	if !dara.IsNil(request.Pages) {
		query["Pages"] = request.Pages
	}

	if !dara.IsNil(request.ProcedurePriority) {
		query["ProcedurePriority"] = request.ProcedurePriority
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.ProductFlow) {
		query["ProductFlow"] = request.ProductFlow
	}

	if !dara.IsNil(request.ReturnFaces) {
		query["ReturnFaces"] = request.ReturnFaces
	}

	if !dara.IsNil(request.ReturnUrl) {
		query["ReturnUrl"] = request.ReturnUrl
	}

	if !dara.IsNil(request.SaveFacePicture) {
		query["SaveFacePicture"] = request.SaveFacePicture
	}

	if !dara.IsNil(request.SceneCode) {
		query["SceneCode"] = request.SceneCode
	}

	if !dara.IsNil(request.SecurityLevel) {
		query["SecurityLevel"] = request.SecurityLevel
	}

	if !dara.IsNil(request.ShowAlbumIcon) {
		query["ShowAlbumIcon"] = request.ShowAlbumIcon
	}

	if !dara.IsNil(request.ShowGuidePage) {
		query["ShowGuidePage"] = request.ShowGuidePage
	}

	if !dara.IsNil(request.ShowOcrResult) {
		query["ShowOcrResult"] = request.ShowOcrResult
	}

	if !dara.IsNil(request.StyleConfig) {
		query["StyleConfig"] = request.StyleConfig
	}

	if !dara.IsNil(request.TargetFacePicture) {
		query["TargetFacePicture"] = request.TargetFacePicture
	}

	if !dara.IsNil(request.TargetFacePictureUrl) {
		query["TargetFacePictureUrl"] = request.TargetFacePictureUrl
	}

	if !dara.IsNil(request.TemplateConfig) {
		query["TemplateConfig"] = request.TemplateConfig
	}

	if !dara.IsNil(request.TemplateRanCount) {
		query["TemplateRanCount"] = request.TemplateRanCount
	}

	if !dara.IsNil(request.TemplateType) {
		query["TemplateType"] = request.TemplateType
	}

	if !dara.IsNil(request.UpdateFaceIfUserExists) {
		query["UpdateFaceIfUserExists"] = request.UpdateFaceIfUserExists
	}

	if !dara.IsNil(request.UseNFC) {
		query["UseNFC"] = request.UseNFC
	}

	if !dara.IsNil(request.VerifyModel) {
		query["VerifyModel"] = request.VerifyModel
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.FacePictureBase64) {
		body["FacePictureBase64"] = request.FacePictureBase64
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("Initialize"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &InitializeResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an authentication session for SDK integration. This operation must be used in conjunction with a client SDK and cannot complete identity verification if called independently. Supported product solutions include eKYC_PRO, eKYC, eKYC_NDI, FACE_IDU, FACE_VERIFY, FACE_LIVENESS_PRO, and ID_OCR_PRO. Before the client initiates authentication, your server calls this operation to create an authentication session and returns a TransactionId. You must deliver this TransactionId to the client to invoke the SDK and complete the authentication. This operation only creates the session and does not perform verification.
//
// @param tmpReq - InitializeV2Request
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return InitializeV2Response
func (client *Client) InitializeV2WithContext(ctx context.Context, tmpReq *InitializeV2Request, runtime *dara.RuntimeOptions) (_result *InitializeV2Response, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &InitializeV2ShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.DocPageConfig) {
		request.DocPageConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DocPageConfig, dara.String("DocPageConfig"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppQualityCheck) {
		query["AppQualityCheck"] = request.AppQualityCheck
	}

	if !dara.IsNil(request.Authorize) {
		query["Authorize"] = request.Authorize
	}

	if !dara.IsNil(request.AutoDocPageConfig) {
		query["AutoDocPageConfig"] = request.AutoDocPageConfig
	}

	if !dara.IsNil(request.AutoRegistration) {
		query["AutoRegistration"] = request.AutoRegistration
	}

	if !dara.IsNil(request.CallbackToken) {
		query["CallbackToken"] = request.CallbackToken
	}

	if !dara.IsNil(request.CallbackUrl) {
		query["CallbackUrl"] = request.CallbackUrl
	}

	if !dara.IsNil(request.ChameleonFrameEnable) {
		query["ChameleonFrameEnable"] = request.ChameleonFrameEnable
	}

	if !dara.IsNil(request.Crop) {
		query["Crop"] = request.Crop
	}

	if !dara.IsNil(request.DateOfBirth) {
		query["DateOfBirth"] = request.DateOfBirth
	}

	if !dara.IsNil(request.DateOfExpiry) {
		query["DateOfExpiry"] = request.DateOfExpiry
	}

	if !dara.IsNil(request.DocName) {
		query["DocName"] = request.DocName
	}

	if !dara.IsNil(request.DocNo) {
		query["DocNo"] = request.DocNo
	}

	if !dara.IsNil(request.DocPageConfigShrink) {
		query["DocPageConfig"] = request.DocPageConfigShrink
	}

	if !dara.IsNil(request.DocScanMode) {
		query["DocScanMode"] = request.DocScanMode
	}

	if !dara.IsNil(request.DocType) {
		query["DocType"] = request.DocType
	}

	if !dara.IsNil(request.DocVideo) {
		query["DocVideo"] = request.DocVideo
	}

	if !dara.IsNil(request.DocumentNumber) {
		query["DocumentNumber"] = request.DocumentNumber
	}

	if !dara.IsNil(request.EditOcrResult) {
		query["EditOcrResult"] = request.EditOcrResult
	}

	if !dara.IsNil(request.Email) {
		query["Email"] = request.Email
	}

	if !dara.IsNil(request.ExperienceCode) {
		query["ExperienceCode"] = request.ExperienceCode
	}

	if !dara.IsNil(request.FaceAttributeCheck) {
		query["FaceAttributeCheck"] = request.FaceAttributeCheck
	}

	if !dara.IsNil(request.FaceGroupCodes) {
		query["FaceGroupCodes"] = request.FaceGroupCodes
	}

	if !dara.IsNil(request.FacePictureFile) {
		query["FacePictureFile"] = request.FacePictureFile
	}

	if !dara.IsNil(request.FacePictureUrl) {
		query["FacePictureUrl"] = request.FacePictureUrl
	}

	if !dara.IsNil(request.FaceRegisterGroupCode) {
		query["FaceRegisterGroupCode"] = request.FaceRegisterGroupCode
	}

	if !dara.IsNil(request.FaceVerifyThreshold) {
		query["FaceVerifyThreshold"] = request.FaceVerifyThreshold
	}

	if !dara.IsNil(request.IdFaceQuality) {
		query["IdFaceQuality"] = request.IdFaceQuality
	}

	if !dara.IsNil(request.IdSpoof) {
		query["IdSpoof"] = request.IdSpoof
	}

	if !dara.IsNil(request.IdThreshold) {
		query["IdThreshold"] = request.IdThreshold
	}

	if !dara.IsNil(request.IsForceFaceCentered) {
		query["IsForceFaceCentered"] = request.IsForceFaceCentered
	}

	if !dara.IsNil(request.LanguageConfig) {
		query["LanguageConfig"] = request.LanguageConfig
	}

	if !dara.IsNil(request.MRTDInput) {
		query["MRTDInput"] = request.MRTDInput
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.MerchantUserId) {
		query["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.MetaInfo) {
		query["MetaInfo"] = request.MetaInfo
	}

	if !dara.IsNil(request.Mobile) {
		query["Mobile"] = request.Mobile
	}

	if !dara.IsNil(request.Model) {
		query["Model"] = request.Model
	}

	if !dara.IsNil(request.NeedMultiFaceCheck) {
		query["NeedMultiFaceCheck"] = request.NeedMultiFaceCheck
	}

	if !dara.IsNil(request.Ocr) {
		query["Ocr"] = request.Ocr
	}

	if !dara.IsNil(request.OcrValueStandard) {
		query["OcrValueStandard"] = request.OcrValueStandard
	}

	if !dara.IsNil(request.Pages) {
		query["Pages"] = request.Pages
	}

	if !dara.IsNil(request.ProcedurePriority) {
		query["ProcedurePriority"] = request.ProcedurePriority
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.ProductFlow) {
		query["ProductFlow"] = request.ProductFlow
	}

	if !dara.IsNil(request.ReturnFaces) {
		query["ReturnFaces"] = request.ReturnFaces
	}

	if !dara.IsNil(request.ReturnUrl) {
		query["ReturnUrl"] = request.ReturnUrl
	}

	if !dara.IsNil(request.SaveFacePicture) {
		query["SaveFacePicture"] = request.SaveFacePicture
	}

	if !dara.IsNil(request.SceneCode) {
		query["SceneCode"] = request.SceneCode
	}

	if !dara.IsNil(request.SceneId) {
		query["SceneId"] = request.SceneId
	}

	if !dara.IsNil(request.SecurityLevel) {
		query["SecurityLevel"] = request.SecurityLevel
	}

	if !dara.IsNil(request.ShowAlbumIcon) {
		query["ShowAlbumIcon"] = request.ShowAlbumIcon
	}

	if !dara.IsNil(request.ShowGuidePage) {
		query["ShowGuidePage"] = request.ShowGuidePage
	}

	if !dara.IsNil(request.ShowOcrResult) {
		query["ShowOcrResult"] = request.ShowOcrResult
	}

	if !dara.IsNil(request.StyleConfig) {
		query["StyleConfig"] = request.StyleConfig
	}

	if !dara.IsNil(request.TargetFacePictureFile) {
		query["TargetFacePictureFile"] = request.TargetFacePictureFile
	}

	if !dara.IsNil(request.TargetFacePictureUrl) {
		query["TargetFacePictureUrl"] = request.TargetFacePictureUrl
	}

	if !dara.IsNil(request.TemplateConfig) {
		query["TemplateConfig"] = request.TemplateConfig
	}

	if !dara.IsNil(request.TemplateRanCount) {
		query["TemplateRanCount"] = request.TemplateRanCount
	}

	if !dara.IsNil(request.TemplateType) {
		query["TemplateType"] = request.TemplateType
	}

	if !dara.IsNil(request.UpdateFaceIfUserExists) {
		query["UpdateFaceIfUserExists"] = request.UpdateFaceIfUserExists
	}

	if !dara.IsNil(request.UseNFC) {
		query["UseNFC"] = request.UseNFC
	}

	if !dara.IsNil(request.VerifyModel) {
		query["VerifyModel"] = request.VerifyModel
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.FacePictureBase64) {
		body["FacePictureBase64"] = request.FacePictureBase64
	}

	if !dara.IsNil(request.TargetFacePicture) {
		body["TargetFacePicture"] = request.TargetFacePicture
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("InitializeV2"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &InitializeV2Response{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Verifies the mobile phone number and name.
//
// Description:
//
// Verifies the authenticity and consistency of a mobile phone number and name against authoritative data sources. Before using this API operation, make sure that you fully understand the billing method and pricing of the mobile phone number and name verification service.
//
// @param request - Mobile2MetaVerifyIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return Mobile2MetaVerifyIntlResponse
func (client *Client) Mobile2MetaVerifyIntlWithContext(ctx context.Context, request *Mobile2MetaVerifyIntlRequest, runtime *dara.RuntimeOptions) (_result *Mobile2MetaVerifyIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Mobile) {
		body["Mobile"] = request.Mobile
	}

	if !dara.IsNil(request.ParamType) {
		body["ParamType"] = request.ParamType
	}

	if !dara.IsNil(request.ProductCode) {
		body["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.UserName) {
		body["UserName"] = request.UserName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("Mobile2MetaVerifyIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &Mobile2MetaVerifyIntlResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Verifies the authenticity and consistency of a mobile phone number, name, and ID card number through authoritative data sources, and returns the cause of inconsistency if they do not match.
//
// @param request - Mobile3MetaVerifyIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return Mobile3MetaVerifyIntlResponse
func (client *Client) Mobile3MetaVerifyIntlWithContext(ctx context.Context, request *Mobile3MetaVerifyIntlRequest, runtime *dara.RuntimeOptions) (_result *Mobile3MetaVerifyIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IdentifyNum) {
		query["IdentifyNum"] = request.IdentifyNum
	}

	if !dara.IsNil(request.Mobile) {
		query["Mobile"] = request.Mobile
	}

	if !dara.IsNil(request.ParamType) {
		query["ParamType"] = request.ParamType
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.UserName) {
		query["UserName"] = request.UserName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("Mobile3MetaVerifyIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &Mobile3MetaVerifyIntlResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a face library.
//
// @param request - ModifyFaceGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyFaceGroupResponse
func (client *Client) ModifyFaceGroupWithContext(ctx context.Context, request *ModifyFaceGroupRequest, runtime *dara.RuntimeOptions) (_result *ModifyFaceGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["Description"] = request.Description
	}

	if !dara.IsNil(request.Id) {
		body["Id"] = request.Id
	}

	if !dara.IsNil(request.Name) {
		body["Name"] = request.Name
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyFaceGroup"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyFaceGroupResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies a face record.
//
// @param request - ModifyFaceRecordRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyFaceRecordResponse
func (client *Client) ModifyFaceRecordWithContext(ctx context.Context, request *ModifyFaceRecordRequest, runtime *dara.RuntimeOptions) (_result *ModifyFaceRecordResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.FaceGroupCode) {
		body["FaceGroupCode"] = request.FaceGroupCode
	}

	if !dara.IsNil(request.ImgOssInfos) {
		body["ImgOssInfos"] = request.ImgOssInfos
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyFaceRecord"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyFaceRecordResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries face libraries.
//
// @param request - QueryFaceGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryFaceGroupResponse
func (client *Client) QueryFaceGroupWithContext(ctx context.Context, request *QueryFaceGroupRequest, runtime *dara.RuntimeOptions) (_result *QueryFaceGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.GroupCode) {
		query["GroupCode"] = request.GroupCode
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryFaceGroup"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryFaceGroupResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries face records.
//
// @param request - QueryFaceRecordRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryFaceRecordResponse
func (client *Client) QueryFaceRecordWithContext(ctx context.Context, request *QueryFaceRecordRequest, runtime *dara.RuntimeOptions) (_result *QueryFaceRecordResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.FaceGroupCode) {
		query["FaceGroupCode"] = request.FaceGroupCode
	}

	if !dara.IsNil(request.FaceId) {
		query["FaceId"] = request.FaceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.MerchantUserId) {
		query["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegistrationType) {
		query["RegistrationType"] = request.RegistrationType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryFaceRecord"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryFaceRecordResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a temporary token.
//
// @param request - TempAccessTokenIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return TempAccessTokenIntlResponse
func (client *Client) TempAccessTokenIntlWithContext(ctx context.Context, request *TempAccessTokenIntlRequest, runtime *dara.RuntimeOptions) (_result *TempAccessTokenIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Type) {
		body["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("TempAccessTokenIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &TempAccessTokenIntlResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the temporary URL of a file.
//
// @param request - TempOssUrlIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return TempOssUrlIntlResponse
func (client *Client) TempOssUrlIntlWithContext(ctx context.Context, request *TempOssUrlIntlRequest, runtime *dara.RuntimeOptions) (_result *TempOssUrlIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ObjectName) {
		body["ObjectName"] = request.ObjectName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("TempOssUrlIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &TempOssUrlIntlResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}
