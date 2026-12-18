// This file is auto-generated, don't edit it. Thanks.
package client

import (
	gatewayclient "github.com/alibabacloud-go/alibabacloud-gateway-pop/client"
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	openapiutil "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	"github.com/alibabacloud-go/tea/dara"
)

type Client struct {
	openapi.Client
	DisableSDKError *bool
	EnableValidate  *bool
}

func NewClient(config *openapiutil.Config) (*Client, error) {
	client := new(Client)
	err := client.Init(config)
	return client, err
}

func (client *Client) Init(config *openapiutil.Config) (_err error) {
	_err = client.Client.Init(config)
	if _err != nil {
		return _err
	}
	client.ProductId = dara.String("QwenB2BMed")
	gatewayClient, _err := gatewayclient.NewClient()
	if _err != nil {
		return _err
	}

	client.Spi = gatewayClient
	client.EndpointRule = dara.String("regional")
	_err = client.CheckConfig(config)
	if _err != nil {
		return _err
	}
	client.Endpoint, _err = client.GetEndpoint(dara.String("qwenb2bmed"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
	if _err != nil {
		return _err
	}

	return nil
}

func (client *Client) GetEndpoint(productId *string, regionId *string, endpointRule *string, network *string, suffix *string, endpointMap map[string]*string, endpoint *string) (_result *string, _err error) {
	if !dara.IsNil(endpoint) {
		_result = endpoint
		return _result, _err
	}

	if !dara.IsNil(endpointMap) && !dara.IsNil(endpointMap[dara.StringValue(regionId)]) {
		_result = endpointMap[dara.StringValue(regionId)]
		return _result, _err
	}

	_body, _err := openapiutil.GetEndpointRules(productId, regionId, endpointRule, network, suffix)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 为当前阿里云主账号申请开通千问健康服务。
//
// Description:
//
// # OpenService 开通千问健康服务\n\n调用本接口为当前阿里云主账号申请开通千问健康服务。无需填写业务参数，系统会根据账号信息获取租户名称。\n\n**调用即提交开通申请，请确认需要开通后再调用。**\n\n## 1. 接口与调用准备\n\n| 项目 | 取值 |\n| --- | --- |\n| 产品 / Action / Version | `QwenB2BMed` / `OpenService` / `2026-12-15` |\n| 方法与路径 | `POST /v1/api/medical/openService`（无 query 参数） |\n| POP 服务域名（Endpoint） | `qwenb2bmed.cn-zhangjiakou.aliyuncs.com` |\n| 完整请求地址 | `https://qwenb2bmed.cn-zhangjiakou.aliyuncs.com/v1/api/medical/openService` |\n| 响应格式 | JSON |\n| RAM Action | `qwenb2bmed:OpenService` |\n\n本接口仅使用阿里云 OpenAPI 鉴权，无需另行计算业务签名。\n\n- 申请开通时，请使用阿里云主账号或具有 `qwenb2bmed:OpenService` 权限的 RAM 用户。服务开通在所属主账号下。自助申请不支持使用 STS 角色。\n- 服务开通前请保存订单号和首次收到的业务凭据。\n\n## 2. 请求说明\n\n发送空正文的 HTTPS POST 请求，无需传入业务请求头、查询参数或 JSON 对象。使用 ACS3 签名时，请对空字节串计算 SHA-256 摘要。\n\n阿里云 OpenAPI ACS3 鉴权头（`Authorization`、`x-acs-action: OpenService`、`x-acs-version: 2026-12-15`、`x-acs-date`、`x-acs-signature-nonce`、`x-acs-content-sha256`）由阿里云 OpenAPI SDK 或 ACS3 签名器生成。\n\n## 3. 响应与状态处理\n\n```ts\ninterface MedicalOpenServiceResponse {\n  status: "OPENING" | "ACTIVE" | "ALREADY_OPENED" | "ORDER_UNKNOWN" | "REJECTED";\n  orderId?: string;\n  spInstanceId?: string;\n  accessKey?: string;\n  secretKey?: string;\n}\n```\n\n| 字段 | 类型 | 必填 | 说明 |\n| --- | --- | --- | --- |\n| `status` | string | 是 | 本次调用状态，取值与处理方式见下表。 |\n| `orderId` | string | 否 | 本次开通申请关联的订单号，按字符串保存。 |\n| `spInstanceId` | string | 否 | 服务实例标识，自助开通时可忽略。 |\n| `accessKey` | string | 否 | 满足交付条件时返回的业务接入 AK。调用本版本 OpenAPI 无需使用。 |\n| `secretKey` | string | 否 | 与 `accessKey` 配套的密钥。请妥善保管，切勿随请求传输或写入日志。 |\n\n| `status` | 含义与客户端处理建议 |\n| --- | --- |\n| `OPENING` | 申请已受理，服务尚未生效。请保存订单号及返回的凭据。 |\n| `ACTIVE` | 服务已确认开通，可按已获授权范围调用医疗业务接口。 |\n| `ALREADY_OPENED` | 当前账号此前已完成医疗服务开通。再次自助调用只返回此状态。 |\n| `ORDER_UNKNOWN` | 暂无法确认创单结果，不代表必定失败。请保留 错误响应中的业务请求号 与响应头 `x-acs-request-id` 核实后再决定是否重试。 |\n| `REJECTED` | 开通申请未获通过，请检查阿里云账号状态及可用额度。 |\n\n**确认开通结果**　收到 `OPENING` 后，请稍候并使用同一身份重新签名调用。收到 `ALREADY_OPENED` 表示已完成开通。若长时间未完成，请提供订单号及请求号联系服务支持。\n\n**如何保存和找回凭据**　首次收到 `accessKey` 和 `secretKey` 时请立即安全保存。订单尚未完成且仍在 10 分钟交付期内，可用原调用身份重新签名调用。凭据仍有效且符合交付条件时可再次获取。服务开通后，重复提交不会再次返回密钥。若已丢失，请联系服务支持处理，提供订单号及请求号即可，切勿发送密钥。\n\n## 4. 请求与响应示例\n\n### 4.1 首次自助开通\n\n向上表中的完整请求地址发送已签名的 POST 请求，请求正文留空。\n\n自助开通受理且满足凭据交付条件时，响应示例如下。\n\n```json\n{\n  "status": "OPENING",\n  "orderId": "2000000000000001",\n  "accessKey": "QWBRVhBTVBMRS1OT1QtQS1L****",\n  "secretKey": "RVhBTVBMRS1TRUNSRVQtRE8tTk9ULVVTRS0wMDA****"\n}\n```\n\n医疗服务已开通后再次自助申请，响应如下。\n\n```json\n{"status":"ALREADY_OPENED"}\n```\n\n### 4.2 Python 3 开通示例\n\n**运行脚本会提交开通申请。*	- 请先确认当前账号和服务，再设置环境变量 `POP_ACCESS_KEY_ID`、`POP_ACCESS_KEY_SECRET`。\n\n脚本适用于 Linux 或 macOS。请将 `CREDENTIAL_DIR` 设为仅自己可访问的本地目录，放在代码仓库之外。脚本使用随机文件名保存收到的凭据，仅当前用户可读写。请及时转存至密钥管理服务，并妥善清理临时文件。\n\n```python\nimport datetime, hashlib, hmac, http.client, json, os, secrets\n\ndef sha(data):\n    return hashlib.sha256(data).hexdigest()\n\ndef mac(secret, value):\n    return hmac.new(secret.encode("utf-8"), value.encode("utf-8"), hashlib.sha256).hexdigest()\n\nhost = "qwenb2bmed.cn-zhangjiakou.aliyuncs.com"\npath = "/v1/api/medical/openService"\nimport tempfile\nprivate_dir = os.environ["CREDENTIAL_DIR"]\nif not os.path.isdir(private_dir) or os.stat(private_dir).st_mode & 0o077:\n    raise ValueError("请将 CREDENTIAL_DIR 设为仅自己可访问的目录")\n\npayload = b""\npayload_hash = sha(payload)\n\nheaders = {\n    "Host": host,\n    "Content-Type": "application/json",\n    "Accept": "application/json",\n    "x-acs-action": "OpenService",\n    "x-acs-version": "2026-12-15",\n    "x-acs-date": datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),\n    "x-acs-signature-nonce": secrets.token_hex(16),\n    "x-acs-content-sha256": payload_hash,\n}\nsigned_items = sorted(\n    (k.lower(), v.strip())\n    for k, v in headers.items()\n    if k.lower() in ("host", "content-type") or k.lower().startswith("x-acs-")\n)\ncanonical_headers = "".join(k + ":" + v + "\\n" for k, v in signed_items)\nsigned_headers = ";".join(k for k, _ in signed_items)\ncanonical_request = "\\n".join(("POST", path, "", canonical_headers, signed_headers, payload_hash))\npop_signature = mac(\n    os.environ["POP_ACCESS_KEY_SECRET"],\n    "ACS3-HMAC-SHA256\\n" + sha(canonical_request.encode("utf-8")),\n)\nheaders["Authorization"] = (\n    "ACS3-HMAC-SHA256 Credential=" + os.environ["POP_ACCESS_KEY_ID"]\n    + ",SignedHeaders=" + signed_headers + ",Signature=" + pop_signature\n)\n\nconnection = http.client.HTTPSConnection(host, timeout=30)\ntry:\n    connection.request("POST", path, body=payload, headers=headers)\n    response = connection.getresponse()\n    print("HTTP", response.status, "POP RequestId:", response.getheader("x-acs-request-id"))\n    result = json.loads(response.read())\n    if result.get("accessKey") and result.get("secretKey"):\n        with tempfile.NamedTemporaryFile(mode="w", encoding="utf-8", dir=private_dir,\n                                         prefix="qwenb2bmed-", suffix=".json", delete=False) as store:\n            json.dump({k: result[k] for k in ("accessKey", "secretKey")}, store)\n        print("凭据已保存至", store.name)\n    print("状态", result.get("status"), "订单号", result.get("orderId"),\n          "错误码", (result.get("error") or {}).get("code") or result.get("Code"))\nfinally:\n    connection.close()\n```\n\n## 5. 错误处理\n\n排查问题时请同时记录 `error.request_id` 和响应头 `x-acs-request-id`。\n\n| HTTP | 错误码 | 原因与处理建议 |\n| --- | --- | --- |\n| 400 | `INVALID_REQUEST` | 请检查请求方法与地址，移除业务参数并将请求正文留空。 |\n| 401 | `NANTIANMEN_ORIGIN_UNVERIFIED` | 请使用上表的完整请求地址。若仍然失败，请提供请求号联系服务支持。 |\n| 503 | `NANTIANMEN_ORIGIN_UNVERIFIED` | 服务暂时不可用，请稍后重试。 |\n| 403 | `NANTIANMEN_ACCOUNT_UNVERIFIED` | 自助申请时请使用阿里云主账号或获授权的 RAM 用户，核对 `qwenb2bmed:OpenService` 权限。STS 角色不能自助申请开通。 |\n| 409 | `CREDENTIAL_TRANSITION_LIMIT` / `CREDENTIAL_SECRET_UNAVAILABLE` | 暂时无法发放业务凭据，请联系服务支持。 |\n| 409 | `NANTIANMEN_ACCOUNT_ALREADY_BOUND` | 当前账号已有关联记录，请联系服务支持核对开通信息。 |\n| 409 | `NANTIANMEN_ORDER_OWNERSHIP_CONFLICT` | 请核对订单所属账号，必要时提供订单号联系服务支持。 |\n| 409 | `NANTIANMEN_ORDER_MISMATCH` | 订单信息不匹配。请保留请求号和订单号，联系服务支持。 |\n| 503 | `NANTIANMEN_ORDER_UNAVAILABLE` | 暂时无法确认订单状态。请稍后查询，勿连续提交申请。 |\n| 503 | `NANTIANMEN_OPEN_UNAVAILABLE` | 服务暂不可用或达到并发保护上限，请稍后退避重试。 |
//
// @param request - OpenServiceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return OpenServiceResponse
func (client *Client) OpenServiceWithOptions(request *OpenServiceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *OpenServiceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("OpenService"),
		Version:     dara.String("2026-12-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v1/api/medical/openService"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &OpenServiceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 为当前阿里云主账号申请开通千问健康服务。
//
// Description:
//
// # OpenService 开通千问健康服务\n\n调用本接口为当前阿里云主账号申请开通千问健康服务。无需填写业务参数，系统会根据账号信息获取租户名称。\n\n**调用即提交开通申请，请确认需要开通后再调用。**\n\n## 1. 接口与调用准备\n\n| 项目 | 取值 |\n| --- | --- |\n| 产品 / Action / Version | `QwenB2BMed` / `OpenService` / `2026-12-15` |\n| 方法与路径 | `POST /v1/api/medical/openService`（无 query 参数） |\n| POP 服务域名（Endpoint） | `qwenb2bmed.cn-zhangjiakou.aliyuncs.com` |\n| 完整请求地址 | `https://qwenb2bmed.cn-zhangjiakou.aliyuncs.com/v1/api/medical/openService` |\n| 响应格式 | JSON |\n| RAM Action | `qwenb2bmed:OpenService` |\n\n本接口仅使用阿里云 OpenAPI 鉴权，无需另行计算业务签名。\n\n- 申请开通时，请使用阿里云主账号或具有 `qwenb2bmed:OpenService` 权限的 RAM 用户。服务开通在所属主账号下。自助申请不支持使用 STS 角色。\n- 服务开通前请保存订单号和首次收到的业务凭据。\n\n## 2. 请求说明\n\n发送空正文的 HTTPS POST 请求，无需传入业务请求头、查询参数或 JSON 对象。使用 ACS3 签名时，请对空字节串计算 SHA-256 摘要。\n\n阿里云 OpenAPI ACS3 鉴权头（`Authorization`、`x-acs-action: OpenService`、`x-acs-version: 2026-12-15`、`x-acs-date`、`x-acs-signature-nonce`、`x-acs-content-sha256`）由阿里云 OpenAPI SDK 或 ACS3 签名器生成。\n\n## 3. 响应与状态处理\n\n```ts\ninterface MedicalOpenServiceResponse {\n  status: "OPENING" | "ACTIVE" | "ALREADY_OPENED" | "ORDER_UNKNOWN" | "REJECTED";\n  orderId?: string;\n  spInstanceId?: string;\n  accessKey?: string;\n  secretKey?: string;\n}\n```\n\n| 字段 | 类型 | 必填 | 说明 |\n| --- | --- | --- | --- |\n| `status` | string | 是 | 本次调用状态，取值与处理方式见下表。 |\n| `orderId` | string | 否 | 本次开通申请关联的订单号，按字符串保存。 |\n| `spInstanceId` | string | 否 | 服务实例标识，自助开通时可忽略。 |\n| `accessKey` | string | 否 | 满足交付条件时返回的业务接入 AK。调用本版本 OpenAPI 无需使用。 |\n| `secretKey` | string | 否 | 与 `accessKey` 配套的密钥。请妥善保管，切勿随请求传输或写入日志。 |\n\n| `status` | 含义与客户端处理建议 |\n| --- | --- |\n| `OPENING` | 申请已受理，服务尚未生效。请保存订单号及返回的凭据。 |\n| `ACTIVE` | 服务已确认开通，可按已获授权范围调用医疗业务接口。 |\n| `ALREADY_OPENED` | 当前账号此前已完成医疗服务开通。再次自助调用只返回此状态。 |\n| `ORDER_UNKNOWN` | 暂无法确认创单结果，不代表必定失败。请保留 错误响应中的业务请求号 与响应头 `x-acs-request-id` 核实后再决定是否重试。 |\n| `REJECTED` | 开通申请未获通过，请检查阿里云账号状态及可用额度。 |\n\n**确认开通结果**　收到 `OPENING` 后，请稍候并使用同一身份重新签名调用。收到 `ALREADY_OPENED` 表示已完成开通。若长时间未完成，请提供订单号及请求号联系服务支持。\n\n**如何保存和找回凭据**　首次收到 `accessKey` 和 `secretKey` 时请立即安全保存。订单尚未完成且仍在 10 分钟交付期内，可用原调用身份重新签名调用。凭据仍有效且符合交付条件时可再次获取。服务开通后，重复提交不会再次返回密钥。若已丢失，请联系服务支持处理，提供订单号及请求号即可，切勿发送密钥。\n\n## 4. 请求与响应示例\n\n### 4.1 首次自助开通\n\n向上表中的完整请求地址发送已签名的 POST 请求，请求正文留空。\n\n自助开通受理且满足凭据交付条件时，响应示例如下。\n\n```json\n{\n  "status": "OPENING",\n  "orderId": "2000000000000001",\n  "accessKey": "QWBRVhBTVBMRS1OT1QtQS1L****",\n  "secretKey": "RVhBTVBMRS1TRUNSRVQtRE8tTk9ULVVTRS0wMDA****"\n}\n```\n\n医疗服务已开通后再次自助申请，响应如下。\n\n```json\n{"status":"ALREADY_OPENED"}\n```\n\n### 4.2 Python 3 开通示例\n\n**运行脚本会提交开通申请。*	- 请先确认当前账号和服务，再设置环境变量 `POP_ACCESS_KEY_ID`、`POP_ACCESS_KEY_SECRET`。\n\n脚本适用于 Linux 或 macOS。请将 `CREDENTIAL_DIR` 设为仅自己可访问的本地目录，放在代码仓库之外。脚本使用随机文件名保存收到的凭据，仅当前用户可读写。请及时转存至密钥管理服务，并妥善清理临时文件。\n\n```python\nimport datetime, hashlib, hmac, http.client, json, os, secrets\n\ndef sha(data):\n    return hashlib.sha256(data).hexdigest()\n\ndef mac(secret, value):\n    return hmac.new(secret.encode("utf-8"), value.encode("utf-8"), hashlib.sha256).hexdigest()\n\nhost = "qwenb2bmed.cn-zhangjiakou.aliyuncs.com"\npath = "/v1/api/medical/openService"\nimport tempfile\nprivate_dir = os.environ["CREDENTIAL_DIR"]\nif not os.path.isdir(private_dir) or os.stat(private_dir).st_mode & 0o077:\n    raise ValueError("请将 CREDENTIAL_DIR 设为仅自己可访问的目录")\n\npayload = b""\npayload_hash = sha(payload)\n\nheaders = {\n    "Host": host,\n    "Content-Type": "application/json",\n    "Accept": "application/json",\n    "x-acs-action": "OpenService",\n    "x-acs-version": "2026-12-15",\n    "x-acs-date": datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),\n    "x-acs-signature-nonce": secrets.token_hex(16),\n    "x-acs-content-sha256": payload_hash,\n}\nsigned_items = sorted(\n    (k.lower(), v.strip())\n    for k, v in headers.items()\n    if k.lower() in ("host", "content-type") or k.lower().startswith("x-acs-")\n)\ncanonical_headers = "".join(k + ":" + v + "\\n" for k, v in signed_items)\nsigned_headers = ";".join(k for k, _ in signed_items)\ncanonical_request = "\\n".join(("POST", path, "", canonical_headers, signed_headers, payload_hash))\npop_signature = mac(\n    os.environ["POP_ACCESS_KEY_SECRET"],\n    "ACS3-HMAC-SHA256\\n" + sha(canonical_request.encode("utf-8")),\n)\nheaders["Authorization"] = (\n    "ACS3-HMAC-SHA256 Credential=" + os.environ["POP_ACCESS_KEY_ID"]\n    + ",SignedHeaders=" + signed_headers + ",Signature=" + pop_signature\n)\n\nconnection = http.client.HTTPSConnection(host, timeout=30)\ntry:\n    connection.request("POST", path, body=payload, headers=headers)\n    response = connection.getresponse()\n    print("HTTP", response.status, "POP RequestId:", response.getheader("x-acs-request-id"))\n    result = json.loads(response.read())\n    if result.get("accessKey") and result.get("secretKey"):\n        with tempfile.NamedTemporaryFile(mode="w", encoding="utf-8", dir=private_dir,\n                                         prefix="qwenb2bmed-", suffix=".json", delete=False) as store:\n            json.dump({k: result[k] for k in ("accessKey", "secretKey")}, store)\n        print("凭据已保存至", store.name)\n    print("状态", result.get("status"), "订单号", result.get("orderId"),\n          "错误码", (result.get("error") or {}).get("code") or result.get("Code"))\nfinally:\n    connection.close()\n```\n\n## 5. 错误处理\n\n排查问题时请同时记录 `error.request_id` 和响应头 `x-acs-request-id`。\n\n| HTTP | 错误码 | 原因与处理建议 |\n| --- | --- | --- |\n| 400 | `INVALID_REQUEST` | 请检查请求方法与地址，移除业务参数并将请求正文留空。 |\n| 401 | `NANTIANMEN_ORIGIN_UNVERIFIED` | 请使用上表的完整请求地址。若仍然失败，请提供请求号联系服务支持。 |\n| 503 | `NANTIANMEN_ORIGIN_UNVERIFIED` | 服务暂时不可用，请稍后重试。 |\n| 403 | `NANTIANMEN_ACCOUNT_UNVERIFIED` | 自助申请时请使用阿里云主账号或获授权的 RAM 用户，核对 `qwenb2bmed:OpenService` 权限。STS 角色不能自助申请开通。 |\n| 409 | `CREDENTIAL_TRANSITION_LIMIT` / `CREDENTIAL_SECRET_UNAVAILABLE` | 暂时无法发放业务凭据，请联系服务支持。 |\n| 409 | `NANTIANMEN_ACCOUNT_ALREADY_BOUND` | 当前账号已有关联记录，请联系服务支持核对开通信息。 |\n| 409 | `NANTIANMEN_ORDER_OWNERSHIP_CONFLICT` | 请核对订单所属账号，必要时提供订单号联系服务支持。 |\n| 409 | `NANTIANMEN_ORDER_MISMATCH` | 订单信息不匹配。请保留请求号和订单号，联系服务支持。 |\n| 503 | `NANTIANMEN_ORDER_UNAVAILABLE` | 暂时无法确认订单状态。请稍后查询，勿连续提交申请。 |\n| 503 | `NANTIANMEN_OPEN_UNAVAILABLE` | 服务暂不可用或达到并发保护上限，请稍后退避重试。 |
//
// @param request - OpenServiceRequest
//
// @return OpenServiceResponse
func (client *Client) OpenService(request *OpenServiceRequest) (_result *OpenServiceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &OpenServiceResponse{}
	_body, _err := client.OpenServiceWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}
