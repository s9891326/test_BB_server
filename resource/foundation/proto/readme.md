# readme.md

## 慣例

### 圖片

後端圖片在欄位上都是一律為base64圖片
前端傳圖片也一律都是傳base64編碼過的圖片

### 通訊

前端和後端溝通一律都以raw json為標準
除了GET的時候使用Params

## go grpc 插件安裝

## 安裝grpc

go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest


## pb文檔說明

* Falsey values (e.g. false, 空字串, 0) 將不會回傳
* Request
    * Optional 非必填
* Request/Response
    * Bytes = Unit8Array or Array<number>

## 檔案前綴說明

### for 客戶端

以client_admin_member為例 

```grpc
  service AdminMemberManagementService {
  // PERMISSION_MEMBER_LIST
  // GET api/admin/member/list
    rpc MemberList (AdminMemberListReq) returns (AdminMemberListResp);
  }
```

 PERMISSION_MEMBER_LIST 表示所該API所需要的權限
 
 然後才是該API的路由

### front

#### client_front

客戶端與前端gateway通訊協議 grpc不需實作 客戶端依grpc上註解表示的路由訪問API

#### logic_front

前端gateway與邏輯引擎的通訊協議 grpc需實作 由 client_front 調用 客戶端依grpc上註解表示的路由訪問API

### admin

#### client_admin

客戶端與後台gateway通訊協議 grpc不需實作

#### logic_admin

後台gateway與邏輯引擎的通訊協議 grpc需實作 由 client_admin 調用
