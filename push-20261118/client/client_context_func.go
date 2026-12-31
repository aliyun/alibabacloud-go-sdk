// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"context"
	openapiutil "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	"github.com/alibabacloud-go/tea/dara"
)

// Summary:
//
// 绑定标签
//
// Description:
//
// 将指定标签（Tag）绑定到目标设备，便于后续在 `PushV2` 中按标签条件圈选人群发送推送。
//
// - **国际地域重要约束**：`KeyType` 当前**仅支持 `DEVICE`**（按设备维度绑定）；传入 `ACCOUNT` 将返回 `InvalidKeyType.Format`，传入 `ALIAS` 将返回 `RegionUnsupported`。
//
// - 单次请求 `ClientKey` 最多传入 **1,000*	- 个设备 ID，`TagName` 最多传入 **100*	- 个标签（单个标签长度不超过 128 个字符）。
//
// - 单个设备最多绑定 **128*	- 个标签，单个应用最多创建 **10,000*	- 个活跃标签；重复绑定相同标签时系统自动幂等去重。
//
// - 若目标标签刚通过 `RemoveTag` 发起删除且仍处于异步清理冷却期，重新绑定该同名标签将返回 `TagInDeleting`（HTTP 405）。
//
// @param request - BindTagRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BindTagResponse
func (client *Client) BindTagWithContext(ctx context.Context, request *BindTagRequest, runtime *dara.RuntimeOptions) (_result *BindTagResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppKey) {
		query["AppKey"] = request.AppKey
	}

	if !dara.IsNil(request.ClientKey) {
		query["ClientKey"] = request.ClientKey
	}

	if !dara.IsNil(request.KeyType) {
		query["KeyType"] = request.KeyType
	}

	if !dara.IsNil(request.TagName) {
		query["TagName"] = request.TagName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BindTag"),
		Version:     dara.String("2026-11-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BindTagResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 取消定时推送任务
//
// Description:
//
// 用于取消通过 `PushV2` 或 `MassPushV2` 创建且尚未开始下发的定时推送任务（`SCHEDULED`），也可用于终止进行中的持续推送任务（`CONTINUOUS_OPEN`）。
//
// - 本接口适用于国际地域（`Version=2026-11-18`，仅支持 HTTPS），需传入与创建任务时一致的 `AppKey` 与 `MessageId`。
//
// - 仅当任务处于可取消状态时操作生效，并同步释放关联配额预留；若任务已开始下发、已完成或已取消，接口将返回 `TaskNotCancellable`（HTTP 409）。
//
// @param request - CancelPushRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CancelPushResponse
func (client *Client) CancelPushWithContext(ctx context.Context, request *CancelPushRequest, runtime *dara.RuntimeOptions) (_result *CancelPushResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppKey) {
		query["AppKey"] = request.AppKey
	}

	if !dara.IsNil(request.MessageId) {
		query["MessageId"] = request.MessageId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CancelPush"),
		Version:     dara.String("2026-11-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CancelPushResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 检查应用推送证书配置状态
//
// Description:
//
// 查询指定应用（`AppKey`）在国际地域的 Android 厂商通道与 iOS APNs 凭据配置及有效期状态。
//
// - **国际地域 `Status` 枚举说明**：`ProductionCertInfo.Status` 与 `DevelopmentCertInfo.Status` 返回 `ACTIVE`（生效中）、`EXPIRED`（已过期）、`INACTIVE`（未启用）或 `UNCONFIGURED`（未配置），请勿仅按 `ExipreTime` 大小判断证书是否可用。
//
// - 当使用 APNs P8 鉴权密钥或未配置证书时，`ExipreTime` 返回 `0`；使用 P12 证书时返回 Unix 毫秒级时间戳（单位：ms）。
//
// - `Android` 字段仅反映国际地域支持的厂商通道（FCM、华为、荣耀、OPPO）是否已配置可用凭据。
//
// @param request - CheckCertificateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckCertificateResponse
func (client *Client) CheckCertificateWithContext(ctx context.Context, request *CheckCertificateRequest, runtime *dara.RuntimeOptions) (_result *CheckCertificateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppKey) {
		query["AppKey"] = request.AppKey
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CheckCertificate"),
		Version:     dara.String("2026-11-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckCertificateResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 批量检查设备有效性
//
// Description:
//
// 用于批量检查指定设备 ID 列表在当前应用（`AppKey`）中的注册与可用状态，便于业务侧排查无效或未注册设备。
//
// - 单次请求 `DeviceIds` 以英文逗号分隔，最多支持校验 **1,000*	- 个设备 ID。
//
// - 仅校验当前地域（`ap-southeast-1`）该应用下的 Android 与 iOS 设备注册记录。
//
// @param request - CheckDevicesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckDevicesResponse
func (client *Client) CheckDevicesWithContext(ctx context.Context, request *CheckDevicesRequest, runtime *dara.RuntimeOptions) (_result *CheckDevicesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppKey) {
		query["AppKey"] = request.AppKey
	}

	if !dara.IsNil(request.DeviceIds) {
		query["DeviceIds"] = request.DeviceIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CheckDevices"),
		Version:     dara.String("2026-11-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckDevicesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询应用标签列表
//
// Description:
//
// 查询指定应用（`AppKey`）下已创建的全部活跃标签名称列表。
//
// - 国际地域（`2026-11-18`）默认最多返回 **10,000*	- 条标签记录，按标签名称字典序排列。
//
// - 返回结果会自动过滤已调用 `RemoveTag` 处于异步删除中（`DELETING`）的标签以及系统内部保留标签。
//
// @param request - ListTagsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListTagsResponse
func (client *Client) ListTagsWithContext(ctx context.Context, request *ListTagsRequest, runtime *dara.RuntimeOptions) (_result *ListTagsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppKey) {
		query["AppKey"] = request.AppKey
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListTags"),
		Version:     dara.String("2026-11-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListTagsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 新版批量推送接口
//
// Description:
//
// *请确保在使用该接口前，已充分了解 EMAS 移动推送产品的[收费方式和价格](https://help.aliyun.com/document_detail/434638.html)。**
//
// 在短时间内需要向大量不同设备或账号分别发送差异化内容的业务场景下，直接循环单推容易触发 QPS 限流。本接口支持单次最多传入 **100*	- 个独立的 `PushTask` 推送任务，按顺序返回对应的 `MessageIds` 列表。
//
// - 本接口适用于国际地域（新加坡 `ap-southeast-1`，API 版本 `2026-11-18`，仅支持 HTTPS），继承 `PushV2` 的全部国际地域能力与通道约束。
//
// - `PushTasks` 中每条任务的 `Action` 仅支持 `PUSH_IMMEDIATELY`（立即推送）与 `SCHEDULED_PUSH`（定时推送）。
//
// - 每条任务的 `Target.Type` 仅支持 `DEVICE` 与 `ACCOUNT`（国际地域默认关闭 `ALIAS`，不支持 `TAG`/`ALL`/`FILE` 及短信补发 `Options.Sms`）。
//
// @param tmpReq - MassPushV2Request
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return MassPushV2Response
func (client *Client) MassPushV2WithContext(ctx context.Context, tmpReq *MassPushV2Request, runtime *dara.RuntimeOptions) (_result *MassPushV2Response, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &MassPushV2ShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.PushTasks) {
		request.PushTasksShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.PushTasks, dara.String("PushTasks"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppKey) {
		query["AppKey"] = request.AppKey
	}

	if !dara.IsNil(request.IdempotentToken) {
		query["IdempotentToken"] = request.IdempotentToken
	}

	if !dara.IsNil(request.PushTasksShrink) {
		query["PushTasks"] = request.PushTasksShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("MassPushV2"),
		Version:     dara.String("2026-11-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &MassPushV2Response{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 新版高级推送接口
//
// Description:
//
// *请确保在使用该接口前，已充分了解 EMAS 移动推送产品的[收费方式和价格](https://help.aliyun.com/document_detail/434638.html)。**
//
// 本接口适用于国际地域（新加坡 `ap-southeast-1`，API 版本 `2026-11-18`，接入点 `emaspush.ap-southeast-1.aliyuncs.com`，仅支持 HTTPS 协议），支持 **Android*	- 与 **iOS*	- 平台推送（暂不支持 HarmonyOS）。
//
// - 应用按创建时所属地域严格隔离，调用时需传入归属于当前地域的 `AppKey`，跨地域调用将返回 `AppRegionMismatch`。
//
// - Android 厂商通道支持 FCM、华为、荣耀与 OPPO（暂不支持小米、vivo、魅族及 Android ACCS 通道）；iOS 支持 APNs（P8/P12）与自有长连（ELS）。
//
// - 国际地域暂不支持短信补发（`Options.Sms`）、别名推送（`Target.Type=ALIAS`）及纯 `NOT` 标签表达式，传入将返回 `RegionUnsupported` 或参数校验错误。
//
// - 纯 FCM 透传消息载荷（`Title` + `Body` JSON）上限为 2,800 字节；全量/标签广播任务默认间隔 1 秒流控，超限返回 `Throttling.User`。
//
// @param tmpReq - PushV2Request
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return PushV2Response
func (client *Client) PushV2WithContext(ctx context.Context, tmpReq *PushV2Request, runtime *dara.RuntimeOptions) (_result *PushV2Response, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &PushV2ShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.PushTask) {
		request.PushTaskShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.PushTask, dara.String("PushTask"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppKey) {
		query["AppKey"] = request.AppKey
	}

	if !dara.IsNil(request.IdempotentToken) {
		query["IdempotentToken"] = request.IdempotentToken
	}

	if !dara.IsNil(request.PushTaskShrink) {
		query["PushTask"] = request.PushTaskShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("PushV2"),
		Version:     dara.String("2026-11-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &PushV2Response{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询设备详情
//
// Description:
//
// 查询单个已注册设备在当前应用（`AppKey`）下的详细信息，包括平台类型、推送开关、长连接在线态、绑定账号、标签及最近活跃时间。
//
// - `DeviceType` 返回全大写平台标识（`ANDROID` 或 `IOS`），国际地域不包含 HarmonyOS 设备。
//
// - `DeviceToken` 返回当前主活跃通道地址并强制进行安全脱敏展示。
//
// - 国际地域暂不支持手机号绑定与别名（Alias）能力，`PhoneNumber` 与 `Alias` 默认返回空字符串；`LastOnlineTime` 采用 ISO 8601 UTC 格式。
//
// @param request - QueryDeviceInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryDeviceInfoResponse
func (client *Client) QueryDeviceInfoWithContext(ctx context.Context, request *QueryDeviceInfoRequest, runtime *dara.RuntimeOptions) (_result *QueryDeviceInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppKey) {
		query["AppKey"] = request.AppKey
	}

	if !dara.IsNil(request.DeviceId) {
		query["DeviceId"] = request.DeviceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryDeviceInfo"),
		Version:     dara.String("2026-11-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryDeviceInfoResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 设备新增与留存
//
// Description:
//
// 查询应用维度的每日新增设备数（`NEW`）或累计设备总数（`TOTAL`）统计数据。
//
// - **统计时区与周期限制**：国际地域统一按 **UTC（零时区）*	- 切日，仅支持按天返回；`StartTime` 与 `EndTime` 均采用 ISO 8601 UTC 格式（`YYYY-MM-DDThh:mm:ssZ`），查询跨度最长不超过 **31 天**，且 `StartTime` 不可晚于 `EndTime` 或当前时间。
//
// - `DeviceType` 支持 `ALL`、`ANDROID`、`iOS`（国际地域不包含 HarmonyOS 数据），不传默认 `ALL`。
//
// @param request - QueryDeviceStatRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryDeviceStatResponse
func (client *Client) QueryDeviceStatWithContext(ctx context.Context, request *QueryDeviceStatRequest, runtime *dara.RuntimeOptions) (_result *QueryDeviceStatResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppKey) {
		query["AppKey"] = request.AppKey
	}

	if !dara.IsNil(request.DeviceType) {
		query["DeviceType"] = request.DeviceType
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.QueryType) {
		query["QueryType"] = request.QueryType
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryDeviceStat"),
		Version:     dara.String("2026-11-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryDeviceStatResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 按账号查询绑定设备列表
//
// Description:
//
// 查询指定业务账号（`Account`）在当前应用（`AppKey`）下已绑定的全部有效设备 ID 列表。
//
// - `Account` 参数按 UTF-8 编码强校验，最大长度不超过 **64 字节**。
//
// - 查询直接回查当前地域设备主表，返回结果按 `DeviceId` 升序排列。
//
// @param request - QueryDevicesByAccountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryDevicesByAccountResponse
func (client *Client) QueryDevicesByAccountWithContext(ctx context.Context, request *QueryDevicesByAccountRequest, runtime *dara.RuntimeOptions) (_result *QueryDevicesByAccountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Account) {
		query["Account"] = request.Account
	}

	if !dara.IsNil(request.AppKey) {
		query["AppKey"] = request.AppKey
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryDevicesByAccount"),
		Version:     dara.String("2026-11-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryDevicesByAccountResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询推送记录列表
//
// Description:
//
// 分页查询指定应用（`AppKey`）的历史推送任务记录，支持按消息类型、目标类型、触发来源与标题/正文关键字组合筛选。
//
// - `StartTime` 与 `EndTime` 为必填项，时间跨度不超过 **31 天**，底层记录默认保留约 **30 天**；所有返回时间字段（`PushTime`）均采用 ISO 8601 UTC 格式。
//
// - 建议使用 `PageSize`（1~100，默认 20）配合 `NextToken` 游标翻页（兼容传统 `Page` 页码翻页）。
//
// - 国际地域不包含 HarmonyOS 及 `ALIAS` 类型的历史推送记录。
//
// @param request - QueryPushRecordsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryPushRecordsResponse
func (client *Client) QueryPushRecordsWithContext(ctx context.Context, request *QueryPushRecordsRequest, runtime *dara.RuntimeOptions) (_result *QueryPushRecordsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppKey) {
		query["AppKey"] = request.AppKey
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Keyword) {
		query["Keyword"] = request.Keyword
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.Page) {
		query["Page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.PushType) {
		query["PushType"] = request.PushType
	}

	if !dara.IsNil(request.Source) {
		query["Source"] = request.Source
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.Target) {
		query["Target"] = request.Target
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryPushRecords"),
		Version:     dara.String("2026-11-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryPushRecordsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询应用维度推送统计
//
// Description:
//
// 查询指定应用（`AppKey`）按天聚合的推送全链路统计数据（受理数、送出数、到达数、打开数、清除数）。
//
// - **国际地域说明**：`Granularity` 当前仅支持 `DAY`（按天统计，T+1 生效），统一按 **UTC（零时区）*	- 切日；查询跨度不超过 **31 天**。
//
// - 国际地域暂不支持短信补发功能，返回结果中的 5 个 `Sms*` 短信统计字段恒为空值（`null`）。
//
// @param request - QueryPushStatByAppRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryPushStatByAppResponse
func (client *Client) QueryPushStatByAppWithContext(ctx context.Context, request *QueryPushStatByAppRequest, runtime *dara.RuntimeOptions) (_result *QueryPushStatByAppResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppKey) {
		query["AppKey"] = request.AppKey
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Granularity) {
		query["Granularity"] = request.Granularity
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryPushStatByApp"),
		Version:     dara.String("2026-11-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryPushStatByAppResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询消息级推送与回执统计
//
// Description:
//
// 查询单条推送消息（`MessageId`）在全生命周期各阶段的汇总统计计数。
//
// - **数据窗口说明**：默认返回 T+1 离线权威统计数据，保留窗口为近 **14 天**（UTC 今日前 14 天至昨日）；当日新发送尚未完成 T+1 汇总前可能返回空列表。
//
// - 国际地域暂不支持短信补发，返回结果中的 5 个 `Sms*` 字段恒为空值（`null`）。
//
// @param request - QueryPushStatByMsgRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryPushStatByMsgResponse
func (client *Client) QueryPushStatByMsgWithContext(ctx context.Context, request *QueryPushStatByMsgRequest, runtime *dara.RuntimeOptions) (_result *QueryPushStatByMsgResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppKey) {
		query["AppKey"] = request.AppKey
	}

	if !dara.IsNil(request.MessageId) {
		query["MessageId"] = request.MessageId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryPushStatByMsg"),
		Version:     dara.String("2026-11-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryPushStatByMsgResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询对象已绑标签
//
// Description:
//
// 查询单个设备在当前移动推送应用下已绑定的标签列表，自动过滤正在删除中的标签。
//
// - **国际地域重要约束**：`KeyType` 当前**仅支持 `DEVICE`**；传入 `ACCOUNT` 将返回 `InvalidKeyType.Format`，传入 `ALIAS` 将返回 `RegionUnsupported`。
//
// - 每次查询仅支持传入单个设备 ID（`ClientKey`）。
//
// @param request - QueryTagsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryTagsResponse
func (client *Client) QueryTagsWithContext(ctx context.Context, request *QueryTagsRequest, runtime *dara.RuntimeOptions) (_result *QueryTagsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppKey) {
		query["AppKey"] = request.AppKey
	}

	if !dara.IsNil(request.ClientKey) {
		query["ClientKey"] = request.ClientKey
	}

	if !dara.IsNil(request.KeyType) {
		query["KeyType"] = request.KeyType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryTags"),
		Version:     dara.String("2026-11-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryTagsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 去重设备统计
//
// Description:
//
// 查询应用维度的去重活跃设备统计数据（T+1 预计算口径，用于账单与活跃规模核对）。
//
// - **统计时区与周期限制**：国际地域统一按 **UTC（零时区）*	- 切日；按 `DAY` 查询时间跨度不超过 **31 天**，按 `MONTH` 查询跨度不超过 **366 天**（超限分别返回 `InvalidPeriod.ExceedMonth` / `InvalidPeriod.ExceedYear`）。
//
// - `Granularity` 区分大小写，仅支持 `DAY` 或 `MONTH`，传入其他值返回 `Invalid.Parameter`（HTTP 400）。
//
// @param request - QueryUniqueDeviceStatRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryUniqueDeviceStatResponse
func (client *Client) QueryUniqueDeviceStatWithContext(ctx context.Context, request *QueryUniqueDeviceStatRequest, runtime *dara.RuntimeOptions) (_result *QueryUniqueDeviceStatResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppKey) {
		query["AppKey"] = request.AppKey
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Granularity) {
		query["Granularity"] = request.Granularity
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryUniqueDeviceStat"),
		Version:     dara.String("2026-11-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryUniqueDeviceStatResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 删除应用标签
//
// Description:
//
// 删除当前应用（`AppKey`）下的指定标签名称。
//
// - 调用成功后标签会立即标记为删除中（`DELETING`），后台将异步清理所有设备的该标签绑定关系，耗时取决于该标签绑定的设备规模。
//
// - **删除冷却期提示**：在后台异步清理完成前，请勿重新绑定或重建同名标签；冷却期内调用 `BindTag` 绑定同名标签将返回 `TagInDeleting`（HTTP 405）。建议同一应用删除并重建同名标签至少间隔 5 分钟以上。
//
// @param request - RemoveTagRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveTagResponse
func (client *Client) RemoveTagWithContext(ctx context.Context, request *RemoveTagRequest, runtime *dara.RuntimeOptions) (_result *RemoveTagResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppKey) {
		query["AppKey"] = request.AppKey
	}

	if !dara.IsNil(request.TagName) {
		query["TagName"] = request.TagName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RemoveTag"),
		Version:     dara.String("2026-11-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RemoveTagResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 解绑标签
//
// Description:
//
// 用于解除一个或多个设备与指定标签的绑定关系，解绑后设备不再命中该标签的后续推送。
//
// - **国际地域重要约束**：`KeyType` 当前**仅支持 `DEVICE`**；传入 `ACCOUNT` 将返回 `InvalidKeyType.Format`，传入 `ALIAS` 将返回 `RegionUnsupported`。
//
// - 单次请求 `ClientKey` 最多支持 **1,000*	- 个设备 ID，`TagName` 最多支持 **100*	- 个标签，单个标签长度不超过 128 个字符。
//
// - 解绑操作仅移除设备与标签的关联关系，不会删除应用维度的标签定义；如需彻底删除标签请调用 `RemoveTag`。
//
// @param request - UnbindTagRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UnbindTagResponse
func (client *Client) UnbindTagWithContext(ctx context.Context, request *UnbindTagRequest, runtime *dara.RuntimeOptions) (_result *UnbindTagResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppKey) {
		query["AppKey"] = request.AppKey
	}

	if !dara.IsNil(request.ClientKey) {
		query["ClientKey"] = request.ClientKey
	}

	if !dara.IsNil(request.KeyType) {
		query["KeyType"] = request.KeyType
	}

	if !dara.IsNil(request.TagName) {
		query["TagName"] = request.TagName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UnbindTag"),
		Version:     dara.String("2026-11-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UnbindTagResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}
