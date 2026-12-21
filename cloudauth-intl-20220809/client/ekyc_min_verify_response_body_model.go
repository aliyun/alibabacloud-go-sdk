// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEkycMinVerifyResponseBody interface {
  dara.Model
  String() string
  GoString() string
  SetCode(v string) *EkycMinVerifyResponseBody
  GetCode() *string 
  SetMessage(v string) *EkycMinVerifyResponseBody
  GetMessage() *string 
  SetRequestId(v string) *EkycMinVerifyResponseBody
  GetRequestId() *string 
  SetResult(v *EkycMinVerifyResponseBodyResult) *EkycMinVerifyResponseBody
  GetResult() *EkycMinVerifyResponseBodyResult 
}

type EkycMinVerifyResponseBody struct {
  // The response code.
  // 
  // example:
  // 
  // Success
  Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
  // The response message.
  // 
  // example:
  // 
  // success
  Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
  // The request ID.
  // 
  // example:
  // 
  // 86C40EC3-5940-5F47-995C-BFE90B70E540
  RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
  // The response result.
  Result *EkycMinVerifyResponseBodyResult `json:"Result,omitempty" xml:"Result,omitempty" type:"Struct"`
}

func (s EkycMinVerifyResponseBody) String() string {
  return dara.Prettify(s)
}

func (s EkycMinVerifyResponseBody) GoString() string {
  return s.String()
}

func (s *EkycMinVerifyResponseBody) GetCode() *string  {
  return s.Code
}

func (s *EkycMinVerifyResponseBody) GetMessage() *string  {
  return s.Message
}

func (s *EkycMinVerifyResponseBody) GetRequestId() *string  {
  return s.RequestId
}

func (s *EkycMinVerifyResponseBody) GetResult() *EkycMinVerifyResponseBodyResult  {
  return s.Result
}

func (s *EkycMinVerifyResponseBody) SetCode(v string) *EkycMinVerifyResponseBody {
  s.Code = &v
  return s
}

func (s *EkycMinVerifyResponseBody) SetMessage(v string) *EkycMinVerifyResponseBody {
  s.Message = &v
  return s
}

func (s *EkycMinVerifyResponseBody) SetRequestId(v string) *EkycMinVerifyResponseBody {
  s.RequestId = &v
  return s
}

func (s *EkycMinVerifyResponseBody) SetResult(v *EkycMinVerifyResponseBodyResult) *EkycMinVerifyResponseBody {
  s.Result = v
  return s
}

func (s *EkycMinVerifyResponseBody) Validate() error {
  if s.Result != nil {
    if err := s.Result.Validate(); err != nil {
      return err
    }
  }
  return nil
}

type EkycMinVerifyResponseBodyResult struct {
  // The face verification results in JSON string format.
  // 
  // example:
  // 
  // {
  // 
  //   "facePassed": "Y",
  // 
  //   "faceAttack": "N",
  // 
  //   "faceComparisonScore": 92.5,
  // 
  //   "faceQuality": 85.2,
  // 
  //   "faceOcclusion": "N"
  // 
  // }
  ExtFaceInfo *string `json:"ExtFaceInfo,omitempty" xml:"ExtFaceInfo,omitempty"`
  // The ID document OCR and anti-spoofing results in JSON string format.
  // 
  // example:
  // 
  // {
  // 
  //   "ocrIdPassed": "Y",
  // 
  //   "ocrIdInfoData": {
  // 
  //     "01": {
  // 
  //       "ocrIdPassed": "Y",
  // 
  //       "ocrIdInfo": {
  // 
  //         "name": "zhang*",
  // 
  //         "id_number": "11010119900101****"
  // 
  //       },
  // 
  //       "spoofInfo": {
  // 
  //         "spoofResult": "N",
  // 
  //         "spoofType": []
  // 
  //       }
  // 
  //     }
  // 
  //   }
  // 
  // }
  ExtIdInfo *string `json:"ExtIdInfo,omitempty" xml:"ExtIdInfo,omitempty"`
  // The verification details of the authoritative data source in JSON string format. This parameter is returned only when Authorize is set to T and the corresponding data source is actually called.
  // 
  // example:
  // 
  // {
  // 
  //   "authorityPassed": "Y",
  // 
  //   "authorityComparisonScore": 88.6
  // 
  // }
  ExtSourceInfo *string `json:"ExtSourceInfo,omitempty" xml:"ExtSourceInfo,omitempty"`
  // Indicates whether the authentication is passed. Valid values:
  // 
  // - Y: Passed.
  // 
  // - N: Not passed.
  // 
  // example:
  // 
  // Y
  Passed *string `json:"Passed,omitempty" xml:"Passed,omitempty"`
  // The description of the authentication result. For more information, see the description of Result.SubCode authentication result subcodes.
  // 
  // example:
  // 
  // 200
  SubCode *string `json:"SubCode,omitempty" xml:"SubCode,omitempty"`
  // The unique identifier of the authentication request.
  // 
  // example:
  // 
  // hk573be80f944d95ac812e0*******a8
  TransactionId *string `json:"TransactionId,omitempty" xml:"TransactionId,omitempty"`
}

func (s EkycMinVerifyResponseBodyResult) String() string {
  return dara.Prettify(s)
}

func (s EkycMinVerifyResponseBodyResult) GoString() string {
  return s.String()
}

func (s *EkycMinVerifyResponseBodyResult) GetExtFaceInfo() *string  {
  return s.ExtFaceInfo
}

func (s *EkycMinVerifyResponseBodyResult) GetExtIdInfo() *string  {
  return s.ExtIdInfo
}

func (s *EkycMinVerifyResponseBodyResult) GetExtSourceInfo() *string  {
  return s.ExtSourceInfo
}

func (s *EkycMinVerifyResponseBodyResult) GetPassed() *string  {
  return s.Passed
}

func (s *EkycMinVerifyResponseBodyResult) GetSubCode() *string  {
  return s.SubCode
}

func (s *EkycMinVerifyResponseBodyResult) GetTransactionId() *string  {
  return s.TransactionId
}

func (s *EkycMinVerifyResponseBodyResult) SetExtFaceInfo(v string) *EkycMinVerifyResponseBodyResult {
  s.ExtFaceInfo = &v
  return s
}

func (s *EkycMinVerifyResponseBodyResult) SetExtIdInfo(v string) *EkycMinVerifyResponseBodyResult {
  s.ExtIdInfo = &v
  return s
}

func (s *EkycMinVerifyResponseBodyResult) SetExtSourceInfo(v string) *EkycMinVerifyResponseBodyResult {
  s.ExtSourceInfo = &v
  return s
}

func (s *EkycMinVerifyResponseBodyResult) SetPassed(v string) *EkycMinVerifyResponseBodyResult {
  s.Passed = &v
  return s
}

func (s *EkycMinVerifyResponseBodyResult) SetSubCode(v string) *EkycMinVerifyResponseBodyResult {
  s.SubCode = &v
  return s
}

func (s *EkycMinVerifyResponseBodyResult) SetTransactionId(v string) *EkycMinVerifyResponseBodyResult {
  s.TransactionId = &v
  return s
}

func (s *EkycMinVerifyResponseBodyResult) Validate() error {
  return dara.Validate(s)
}

