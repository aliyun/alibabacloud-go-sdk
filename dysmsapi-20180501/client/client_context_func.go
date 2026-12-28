// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"context"
	openapiutil "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	"github.com/alibabacloud-go/tea/dara"
)

// Summary:
//
// Sends text messages in batches to destinations outside the Chinese mainland.
//
// Description:
//
// - This operation does not support sending text messages to the Chinese mainland.
//
// - The BatchSendMessageToGlobe operation is mainly used for sending small batches of promotional and notification text messages. To send text messages in large batches, use the quick send feature in the Short Message Service (SMS) console.
//
// - If you have requirements for text message timeliness, use the [SendMessageToGlobe](https://www.alibabacloud.com/help/zh/sms/developer-reference/api-dysmsapi-2018-05-01-batchsendmessagetoglobe) operation.
//
// - In a single request, you can send text messages to up to 1,000 mobile phone numbers.
//
// ### QPS limit
//
// The queries per second (QPS) limit for a single user (the same Alibaba Cloud account) is 1 call per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable frequency.
//
// @param request - BatchSendMessageToGlobeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BatchSendMessageToGlobeResponse
func (client *Client) BatchSendMessageToGlobeWithContext(ctx context.Context, request *BatchSendMessageToGlobeRequest, runtime *dara.RuntimeOptions) (_result *BatchSendMessageToGlobeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ChannelId) {
		query["ChannelId"] = request.ChannelId
	}

	if !dara.IsNil(request.From) {
		query["From"] = request.From
	}

	if !dara.IsNil(request.Message) {
		query["Message"] = request.Message
	}

	if !dara.IsNil(request.TaskId) {
		query["TaskId"] = request.TaskId
	}

	if !dara.IsNil(request.To) {
		query["To"] = request.To
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	if !dara.IsNil(request.ValidityPeriod) {
		query["ValidityPeriod"] = request.ValidityPeriod
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BatchSendMessageToGlobe"),
		Version:     dara.String("2018-05-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BatchSendMessageToGlobeResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Reports SMS conversion rate statistics to the Alibaba Cloud international SMS platform.
//
// Description:
//
// Metric descriptions:
//
// - OTP sent: The number of OTP messages sent.
//
// - OTP conversions: The number of OTP conversions. (The user successfully receives the verification code, and the event is reported back.)
//
// Conversion rate = OTP conversions / OTP sent.
//
// @param request - ConversionDataRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ConversionDataResponse
func (client *Client) ConversionDataWithContext(ctx context.Context, request *ConversionDataRequest, runtime *dara.RuntimeOptions) (_result *ConversionDataResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ConversionRate) {
		body["ConversionRate"] = request.ConversionRate
	}

	if !dara.IsNil(request.ReportTime) {
		body["ReportTime"] = request.ReportTime
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ConversionData"),
		Version:     dara.String("2018-05-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ConversionDataResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the SMS delivery records by using the message ID.
//
// Description:
//
// ### QPS limits
//
// The queries per second (QPS) limit on this API operation for a single user (within the same Alibaba Cloud account) is 300 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Call this API operation at a reasonable frequency.
//
// @param request - QueryMessageRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryMessageResponse
func (client *Client) QueryMessageWithContext(ctx context.Context, request *QueryMessageRequest, runtime *dara.RuntimeOptions) (_result *QueryMessageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.MessageId) {
		query["MessageId"] = request.MessageId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryMessage"),
		Version:     dara.String("2018-05-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryMessageResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sends a text message to Hong Kong (China), Macao (China), Taiwan (China), and regions outside the Chinese mainland.
//
// Description:
//
// - You can invoke this operation to send text messages to Hong Kong (China), Macao (China), Taiwan (China), and regions outside the Chinese mainland, or manually send text messages on the [Send node](https://sms.console.alibabacloud.com/batch) interface.
//
// - This operation does not support sending text messages to the Chinese mainland.
//
// - Resource plans cannot be used when your account has an overdue payment. Check your [account balance](https://home.console.alibabacloud.com/home/dashboard/ProductAndService) and [resource plan balance](https://sms-intl.console.aliyun.com/expense) before you invoke this operation.
//
// - Short Message Service (SMS) on the international site is billed based on the commit status of text messages. You are still charged even if the carrier receipt indicates "failed". For details about resource plans and the pay-as-you-go billing method, see [Billing](https://www.alibabacloud.com/help/zh/sms/product-overview/pricing).
//
// ### QPS limit
//
// The queries per second (QPS) limit for a single user (the same Alibaba Cloud account) on this operation is 2,000 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Call this operation at a reasonable frequency.
//
// @param request - SendMessageToGlobeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SendMessageToGlobeResponse
func (client *Client) SendMessageToGlobeWithContext(ctx context.Context, request *SendMessageToGlobeRequest, runtime *dara.RuntimeOptions) (_result *SendMessageToGlobeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ChannelId) {
		query["ChannelId"] = request.ChannelId
	}

	if !dara.IsNil(request.From) {
		query["From"] = request.From
	}

	if !dara.IsNil(request.Message) {
		query["Message"] = request.Message
	}

	if !dara.IsNil(request.TaskId) {
		query["TaskId"] = request.TaskId
	}

	if !dara.IsNil(request.To) {
		query["To"] = request.To
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	if !dara.IsNil(request.ValidityPeriod) {
		query["ValidityPeriod"] = request.ValidityPeriod
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SendMessageToGlobe"),
		Version:     dara.String("2018-05-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SendMessageToGlobeResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sends a text message by using a message template. This operation supports sending text messages only to the Chinese mainland.
//
// Description:
//
// ### Usage notes
//
// The SendMessageWithTemplate operation only supports sending text messages to the Chinese mainland.
//
// @param request - SendMessageWithTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SendMessageWithTemplateResponse
func (client *Client) SendMessageWithTemplateWithContext(ctx context.Context, request *SendMessageWithTemplateRequest, runtime *dara.RuntimeOptions) (_result *SendMessageWithTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ChannelId) {
		query["ChannelId"] = request.ChannelId
	}

	if !dara.IsNil(request.From) {
		query["From"] = request.From
	}

	if !dara.IsNil(request.SmsUpExtendCode) {
		query["SmsUpExtendCode"] = request.SmsUpExtendCode
	}

	if !dara.IsNil(request.TemplateCode) {
		query["TemplateCode"] = request.TemplateCode
	}

	if !dara.IsNil(request.TemplateParam) {
		query["TemplateParam"] = request.TemplateParam
	}

	if !dara.IsNil(request.To) {
		query["To"] = request.To
	}

	if !dara.IsNil(request.ValidityPeriod) {
		query["ValidityPeriod"] = request.ValidityPeriod
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SendMessageWithTemplate"),
		Version:     dara.String("2018-05-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SendMessageWithTemplateResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sends an RCS text, image, video, standalone card, or carousel message to an international mobile phone number. This operation is only supported for international site customers who have activated the international SMS and RCS services. Before calling this operation, ensure that the agent used for sending is registered in the target country or region and the carrier network. The operation synchronously returns the acceptance result. Confirm the delivery and read statuses through receipts.
//
// @param tmpReq - SendRcsMessageRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SendRcsMessageResponse
func (client *Client) SendRcsMessageWithContext(ctx context.Context, tmpReq *SendRcsMessageRequest, runtime *dara.RuntimeOptions) (_result *SendRcsMessageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SendRcsMessageShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Content) {
		request.ContentShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Content, dara.String("Content"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AgentId) {
		query["AgentId"] = request.AgentId
	}

	if !dara.IsNil(request.ContentShrink) {
		query["Content"] = request.ContentShrink
	}

	if !dara.IsNil(request.Extra) {
		query["Extra"] = request.Extra
	}

	if !dara.IsNil(request.Recipient) {
		query["Recipient"] = request.Recipient
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SendRcsMessage"),
		Version:     dara.String("2018-05-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SendRcsMessageResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Reports the delivery status of the SMS message corresponding to each message ID to the Alibaba Cloud international SMS platform.
//
// Description:
//
// Metric description:
//
// - OTP sent: The number of verification codes sent.
//
// - OTP conversions: The number of verification codes successfully received and reported back by users.
//
// Conversion rate = OTP conversions / OTP sent.
//
// > The conversion rate feedback feature may intrude on your business system to some extent. To prevent API call fluctuations from affecting your business logic, consider the following measures:
//
// - Use an asynchronous mode, such as a queue or event-driven approach, to call the API.
//
// - Implement a fallback mechanism to protect your business logic, such as manual fallback or automatic fallback by using a circuit breaker.
//
// @param request - SmsConversionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SmsConversionResponse
func (client *Client) SmsConversionWithContext(ctx context.Context, request *SmsConversionRequest, runtime *dara.RuntimeOptions) (_result *SmsConversionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConversionTime) {
		query["ConversionTime"] = request.ConversionTime
	}

	if !dara.IsNil(request.Delivered) {
		query["Delivered"] = request.Delivered
	}

	if !dara.IsNil(request.MessageId) {
		query["MessageId"] = request.MessageId
	}

	if !dara.IsNil(request.To) {
		query["To"] = request.To
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SmsConversion"),
		Version:     dara.String("2018-05-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SmsConversionResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}
