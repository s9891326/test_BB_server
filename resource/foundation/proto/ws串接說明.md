# WS 串接說明

WS 溝通以二進制協議為主，前四個字節都是 cmd，cmd 以後的字節為 Protocol Buffers 載荷。

## ping pong

ping pong心跳功能以官方定義為主  
參照 RFC 6455, section (5.5.2)(5.5.3) (<https://datatracker.ietf.org/doc/html/rfc6455#section-5.5.2>)

心跳週期: 60秒

## 發送範例

```ts
    WsSend(header: number, data: any) {
        if (this.websocket && this.websocket.readyState === WebSocket.OPEN) {
            const jsonData = new TextEncoder().encode(JSON.stringify(data));
    
            // 將 header 轉換為 4 個字節的 Uint8Array
            const headerArray = new Uint8Array(4);
            const dataView = new DataView(headerArray.buffer);
            dataView.setInt32(0, header, true); // true 表示小端字節序
    
            // 合併 header 和 jsonData
            const combinedData = new Uint8Array(headerArray.length + jsonData.length);
            combinedData.set(headerArray, 0);
            combinedData.set(jsonData, headerArray.length);
    
            // 發送合併後的數據
            this.websocket.send(combinedData);
        } else {
            console.error('WebSocket is not open. Cannot send data.');
        }
    }
```

## 接收範例

```ts
blobToArrayBuffer(blob: Blob): Promise<ArrayBuffer> {
    return new Promise((resolve, reject) => {
        const reader = new FileReader();
        reader.onload = () => resolve(reader.result as ArrayBuffer);
        reader.onerror = reject;
        reader.readAsArrayBuffer(blob);
    });
}

async handleMessage(event: MessageEvent) {
    const data = await this.blobToArrayBuffer(event.data);
    const uint8Array = new Uint8Array(data);
    console.log('handleMessage got message:', uint8Array);

    const uint8ArrayString = String.fromCharCode.apply(null, uint8Array);
    console.log('Uint8Array as string:', uint8ArrayString);

    const dataView = new DataView(uint8Array.buffer);
    const header = dataView.getInt32(0, true); // 取前四字節作為 header，true 表示小端字節序
    const jsonData = new TextDecoder().decode(uint8Array.slice(4));
    const payload = JSON.parse(jsonData); // 改為 Protobuf 的解析方法
    this.dispatchTask(header, payload); // 分發接收工作
    console.log('handleMessage ed:');
}

dispatchTask(header: number, payload: any) {
    switch (header) {
        case Header.cmdJoinRoom:
            console.log('Handling cmdJoinRoom:', payload);
            // 處理加入房間的邏輯
            break;
    }
}
```