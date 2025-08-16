## install protoc-gen-go

```sh
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.6
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
```

## 開發規格說明

- 採用protobuf的接口定義，並使用gRPC的service定義API層的接口，再透過Gin轉換請求數據調用service，暫時不啟動gRPC服務來處理請求
- client_xxx代表跟前端API之間的溝通文件，logic_xxx代表logic_engin內要實作的內容

1. admin_gateway: 後台接口
2. front_gateway: 前台接口
3. logic_engine: 統一處理前後台邏輯
4. logic_consumer: 處理MQ，消費者工作


## 調用關係

如果前後台有可通用的邏輯調用，則在logic定義實現後調用，而後台不會去調用前台的的功能
ex: LogicFrontPlatform.GetSkinList LogicFrontPlatform.GetBoxList

和這兩個api通用 AdminBlindBox.BlindBoxSkinList AdminBlindBox.BlindBoxList
因此從front的邏輯實現調用admin的邏輯實現 其他類似的功能也用相同的關係設計 或另行討論

