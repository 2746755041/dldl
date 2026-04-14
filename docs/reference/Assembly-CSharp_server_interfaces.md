# Assembly-CSharp 服务端交互接口整理

## 1. 结论先看

这份 `Assembly-CSharp` 里与服务端交互的逻辑，主要分成 3 类：

1. 登录/平台 HTTP 接口
2. 资源更新/CDN 下载接口
3. 游戏主业务 Socket 接口

最关键的结论：

- 业务主协议不是把所有消息结构都硬编码在 C# 里，而是通过 `protocol/protocol.json` 动态描述，再交给 Lua 层消费。
- C# 里能明确看到的硬编码 Socket 消息只有 6 个：`104`、`108`、`299`、`2503`、`2506`、`2507`。
- HTTP 侧没有发现 AES/RSA 之类的请求加密，主要是：
  - 明文 QueryString / JSON / Form
  - 若干 `MD5` 签名
  - 服务器列表在 `isZip=true` 时会返回 `GZip` 压缩文本
- Socket 侧也没有看到额外加密，使用的是“自定义二进制帧 + ZigZag/VarInt 编码”。
- HTTPS 证书校验被直接放过了，客户端会接受任意证书。

## 2. 代码里的核心网络入口

### 2.1 HTTP 封装

- `Core\Net\Http\bkg.cs`
  - `jan(...)`：`POST form-urlencoded`
  - `jaq(...)`：`POST json`
  - `jas(...)`：同步 `GET`
  - `jam(...)`：断点续传下载
  - `jav(...)`：取远端文件长度
  - `jax(...)`：创建 `HttpWebRequest`
- `MU\Common\blz.cs`
  - `jty(...)`：Unity 协程 `GET`
  - `jtz(...)`：Unity 协程 `POST form`

### 2.2 Socket 封装

- `Core\Net\Sockets\SocketManager.cs`
- `Core\Net\Sockets\bjx.cs`
- `Core\Net\bjq.cs`
- `Core\Net\bjw.cs`
- `Core\Net\bjs.cs`
- `LuaBridge\Utils\ProtoBridge.cs`

### 2.3 登录桥

- `LuaBridge\Login\GameLoginBridge.cs`

## 3. HTTP 接口清单

## 3.1 登录/平台服接口

这些接口大多是“请求后把返回字符串原样丢给 Lua”，说明 C# 不强校验响应结构，服务端返回 JSON 文本即可。

### A. 导量/引导信息

- 方法：`GET`
- 路径：`{ImportServerUrl}client/login/guide`
- 来源：`GameLoginBridge.F_GetGuideData`
- 参数：
  - `publisher={gth}`
  - `imei={V_SendClickTraceId}`
  - `gid={gtg}`
  - `pid={zj}`
  - `clientVersion={BundleVersion}`
  - `serverVersion={V_ServerControlVersion}`
  - `token={gtf}`
  - `os={pc/android/ios}`
- 说明：
  - 这里名为 `imei`，但代码里实际传的是 `V_SendClickTraceId`
  - 返回内容直接传给 Lua

### B. 服务器列表

- 方法：`GET`
- 路径：`{ServerListUrl}client/main/servers`
- 来源：`GameLoginBridge.F_GetServerList`
- 参数：
  - `publisher`
  - `imei`
  - `gid`
  - `pid`
  - `clientVersion`
  - `serverVersion`
  - `os`
  - `sign`
  - `account`
  - `isZip`
- 特殊点：
  - `isZip=false`：直接按文本处理
  - `isZip=true`：客户端会先把响应文本按 `ISO-8859-1` 取字节，再走 `GZip` 解压，然后按 UTF-8 还原
- 服务端建议：
  - 如果开启 `isZip=true`，返回内容必须与客户端 `bma.jum(...)` 的解压方式兼容

### C. 按区服分组取服务器列表

- 方法：`GET`
- 路径：`{ServerListUrl}client/main/servers`
- 来源：`GameLoginBridge.F_GetServerListByZoneId`
- 比普通服务器列表多一个参数：
  - `zoneId={zoneId}`
  - `isZip={bool}`

### D. 推荐服列表

- 方法：`GET`
- 路径：`{ServerListUrl}client/main/recommend`
- 来源：`GameLoginBridge.F_GetRecommendServerList`
- 参数：
  - `publisher`
  - `imei`
  - `gid`
  - `pid`
  - `clientVersion`
  - `serverVersion`
  - `os`
  - `sign`
  - `account`

### E. 已有角色服务器列表

- 方法：`GET`
- 路径：`{ServerListUrl}client/main/roles`
- 来源：`GameLoginBridge.F_GetRoleServerList`
- 参数：
  - `publisher`
  - `imei`
  - `gid`
  - `pid`
  - `clientVersion`
  - `os`
  - `sign`
  - `account`

### F. 大区列表

- 方法：`GET`
- 路径：`{ServerListUrl}client/main/zones`
- 来源：`GameLoginBridge.F_GetZoneList`
- 参数：
  - `publisher`
  - `imei`
  - `gid`
  - `pid`
  - `clientVersion`
  - `serverVersion`
  - `token={gtf}`
  - `os`
  - `sign`
  - `account`

### G. Web 登录校验

- 方法：`GET`
- 路径：`{ImportServerUrl}client/login/check`
- 来源：`GameLoginBridge.F_WebLoginCheck`
- 参数：
  - `publisher`
  - `imei`
  - `gid`
  - `pid`
  - `clientVersion`
  - `serverVersion`
  - `os`
  - `sign`
  - `account`
  - `cdn=true`
  - `serverId`

### H. 公告

- 方法：`GET`
- 路径：`{NoticeURL}client/notice`
- 来源：`GameLoginBridge.F_GetGameNotice`
- 参数：
  - `gid`
  - `pid`

### I. GM 登录服务器信息

- 方法：`GET`
- 路径：`string.Format(c, d, e)` 后再拼参数
- 来源：`GameLoginBridge.F_GetGMServerData`
- 参数：
  - `serverId`
  - `sign = MD5(d + e + serverId + f)`
- 说明：
  - 这是运营/GM 入口
  - `c/d/e/f` 来自外部传入，不在当前 C# 中硬编码

### J. 通用登录数据拉取

- 方法：`GET`
- 路径：调用者直接传完整 URL
- 来源：`GameLoginBridge.CommonGetLoginData`
- 说明：
  - 客户端只负责 GET 并把文本返回给 Lua

## 3.2 固定域名接口

### A. PC 扫码登录绑定

- 方法：`POST`
- URL：`https://api-support.996a.com/api/client/dlapp/37wan/qr/bindQrcode`
- 来源：`GameLoginBridge.F_StartScanQRLogin`
- `Content-Type`：`application/json;charset=UTF-8`
- JSON：

```json
{
  "time": 1710000000,
  "code": "二维码内容",
  "data": "token__gid__pid",
  "sign": "md5(time + code + 'sAg9DHUSg0COZYG2')"
}
```

### B. 获取 PC 登录二维码

- 方法：`GET`
- URL：`https://api-support.996a.com/api/client/dlapp/37wan/qr/getQrcode`
- 来源：`GameLoginBridge.F_StartGetQRCode`
- 参数：
  - `time`
  - `sign = MD5(time + "sAg9DHUSg0COZYG2")`

### C. 查询扫码登录状态

- 方法：`GET`
- URL：`https://api-support.996a.com/api/client/dlapp/37wan/qr/getQrcodeStatus`
- 来源：`GameLoginBridge.F_StartCheckQRCodeLogin`
- 参数：
  - `time`
  - `code`
  - `sign = MD5(time + code + "sAg9DHUSg0COZYG2")`

### D. 预登录人数

- 方法：`GET`
- URL：`http://api-support-dlapp.996a.com/api/clickInfo/rank`
- 来源：`GameLoginBridge.F_GetPreLoginPlayerNum`
- 参数：
  - `time`
  - `traceId`
  - `sign = MD5("EvuQUw3Iip4umEYI" + time + traceId)`

### E. Oreo 设备上报

- 方法：`GET`
- URL：`https://imei.996a.com`
- 来源：`GameLoginBridge.SendOreoData`
- 参数：
  - `game=dlapp`
  - `plat`
  - `gid`
  - `pid`
  - `imei={V_SendClickTraceId}`
  - `time`

### F. 个推别名绑定

- 方法：`POST`
- URL：`https://oreo-message-push.996a.com/v1/dlapp/37wan/apppush/getui/alias/bind?sign={md5}`
- 来源：`GameLoginBridge.SendGeTuiId`
- `Content-Type`：`application/json;charset=UTF-8`
- 签名：
  - `sign = MD5("dlapp37wanapppushgetuiWlPZXLeCdInkf5bA").ToLower()`
- JSON：

```json
{
  "sync": false,
  "data_list": [
    {
      "tid": "个推 tid",
      "alias": "别名/账号"
    }
  ]
}
```

### G. 点击流上报

- 方法：`GET`
- URL：`{ClickStateUrl}?time=...&plat=...&sid=...&pid=...&gid=...&account=...&traceId=...&type=...`
- 来源：`GameLoginBridge.SendClickState`
- 说明：
  - 服务端只要能接收落库即可
  - 客户端基本不关心返回值

### H. PC 启动校验

- 方法：`GET`
- URL：`https://api-support-dlapp.996a.com/gl/game-check`
- 来源：`GameLoginBridge.PCStartCheck`
- 参数：
  - `uid`
  - `index`
  - `sum`
- 响应要求：
  - 必须能解析成 JSON
  - 且至少满足：

```json
{
  "success": true,
  "pass": true
}
```

  - 否则客户端会退出

## 3.3 日志/运维接口

### A. 配置化日志上报

- 方法：`POST`
- URL：`{UpLoadLogUrl}`
- 来源：`kq.UploadLog(...)`
- `Content-Type`：`application/x-www-form-urlencoded;charset=UTF-8`
- 表单字段：
  - `TradeId={V_SendClickTraceId}`
  - `Uid={账号}`
  - 三选一：
    - `LogError`
    - `LogWarning`
    - `Log`

### B. 错误日志文件上传

- 方法：`POST multipart/form-data`
- URL：`http://admin.37wan.5ypy.com/outer/fetchLog/handleLog`
- 来源：`MU.Manager.bnu`
- 表单字段：
  - `sign = MD5(fileName + "aa2ae43336ac58a459f0c942317f02")`
  - `file = 二进制文件内容`
  - `fileName = 文件名`
- 用途：
  - 上传 `errorlog.txt`、`log.txt`、`sendmsglog.txt`

## 4. 资源更新/CDN 接口

这部分不是业务逻辑服，更像“版本控制 + CDN 文件服务”。

## 4.1 版本入口

基础地址：

- `ResDownLoadURL`
  - `V_WebSerUrl`：资源文件基础地址
  - `V_WebVertxtSerUrl`：版本文本地址

客户端会拉这些文件：

- `ver.txt`
- `ver_shenhe.txt`
- `ver_tishen.txt`

来源：`MU.GameLogic.GameResDownLoad.bmu`

## 4.2 后续动态文件

拉到 `ver*.txt` 后，继续按清单下载：

- 总版本描述 XML
- 配置版本文件
- Lua 版本文件
- AB 版本文件
- AB80 版本文件
- Dll 包
- `protocol/protocol.json`
- 配置 zip
- Lua 脚本 zip
- 本地化文件

这些具体相对路径都不是硬编码常量，而是从前一层版本文件解析出来。

服务端需要满足：

- 正确返回 `Content-Length`
- 支持断点续传 `Range`
- 文件 MD5 与版本清单一致
- 文本文件内容格式与客户端解析器兼容

## 4.3 `protocol.json` 的地位

`protocol/protocol.json` 非常关键：

- 客户端启动后会把它当作消息结构描述
- Socket 握手 `104 -> 108` 时，服务端还会把最新协议 JSON 下发给客户端
- 客户端发现版本变化时会覆盖本地 `protocol/protocol.json`

结论：

- 如果你要自己写服务端，必须同时准备：
  - Socket 消息号
  - 对应字段结构
  - 与客户端兼容的 `protocol.json`

否则只能完成“连上”但无法完成大部分业务消息交互。

## 5. Socket 协议整理

## 5.1 连接方式

- 传输：`TCP`
- 支持主连接和副连接（跨服连接）
- 主连接成功后会进入 `InitData()`，先做消息版本协商

## 5.2 出站帧格式

客户端发送时，格式为：

1. `length`
2. `reservedInt = 0`
3. `msgId`，2 字节
4. `payload`

其中：

- `length` 使用自定义 `ZigZag + VarInt`
- `reservedInt` 也使用 `VarInt`
- `msgId` 是 `short`
- `payload` 内的 `int/long/string` 大多也是走 `VarInt` 系列编码

## 5.3 入站帧格式

客户端收包时流程：

1. 先读 4 字节窗口
2. 从这 4 字节里按自定义 `VarInt` 解出包长
3. 拼完整包体
4. 再顺序读取：
   - `length`
   - `reservedInt`
   - `msgId`
   - `payload`

## 5.4 编码规则

### int / long

- 使用 ZigZag + VarInt
- 相关代码：
  - `Core\Net\bjq.cs`
  - `Core\Net\bjw.cs`
  - `Core\Net\bjx.cs`

### short

- 普通 2 字节

### string

- `ReadBigString()` / `WriteBigString()`
- 前缀是 `VarInt` 长度
- 正文 UTF-8

### ASCII string

- `ReadBigStringAsc()` / `WriteBigStringAsc()`
- 前缀是 `VarInt` 长度
- 正文 ASCII

### long ID / 玩家 ID

- 使用 `bje`
- 本质上是一个长整型包装

## 5.5 握手流程

### 104：客户端 -> 服务端

- 类：`Core\Net\CMessage\bka`
- 字段：
  - `version : string`
- 作用：
  - 客户端上报本地 `MessageVersion`
  - 如果存在 `ForceUpdateJson`，客户端会把 `version` 置空

### 108：服务端 -> 客户端

- 类：`Core\Net\CMessage\bkb`
- 字段：
  - `version : string`
  - `bdq : string`
- 作用：
  - `version`：服务端协议版本号
  - `bdq`：完整 `protocol.json` 文本
- 客户端行为：
  - 如果本地版本与服务端版本不同，就用 `bdq` 覆盖本地协议文件
  - 然后触发 `SocketConnected`

这意味着：

- 你自己写服务端时，第一阶段至少要把 `104/108` 打通
- 否则后面的 Lua 协议层不会初始化完成

## 5.6 当前能直接确认的硬编码消息

### 299

- 类：`Core\Net\CMessage\bkc`
- 字段：
  - `string fzj`
- 语义：
  - 仅从字段看像一个简单字符串消息
  - 具体业务语义仅凭 C# 不能完全确认

### 2503

- 类：`Core\Net\CMessage\bkd`
- 字段：
  - `chattype : int`
  - `targetPlayerId : long`
  - `duration : short`
  - `data : byte[]`
  - `voicetype : byte`
  - `clientId : int`
- 推断：
  - 高概率是“发送语音消息/语音片段上行”

### 2506

- 类：`Core\Net\CMessage\bkf`
- 字段：
  - `chatType : int`
  - `vid : long`
  - `data : byte[]`
  - `voicetype : byte`
- 推断：
  - 高概率是“语音数据块”或“按语音 ID 上传/下发语音二进制”

### 2507

- 类：`Core\Net\CMessage\bke`
- 字段：
  - `chattype : int`
  - `voiceId : long`
  - `content : string`
- 推断：
  - 高概率是“语音转文字”或“语音附带文本”

## 5.7 Lua 驱动的消息分发

Socket 收到消息后：

- 如果 C# 注册了对应消息类，就反序列化成 `bix`
- 如果没有 C# 注册，会检查 Lua 是否注册了协议号
- 最终通过 `bkj.ReceiveSocketMessage(...)` 把池化后的 `int/string/float/uint` 数据交给 Lua

这说明：

- 真正的大部分战斗/角色/背包/任务/场景协议，不在当前 C# 里
- 它们在：
  - Lua
  - `protocol.json`

所以“完整业务服”无法只靠这份 C# 100% 还原。

## 5.8 Lua 深挖结果

这一轮继续深挖后，已经拿到了本机安装包里的真实 Lua 协议类与注册表，不再只是“推测 Lua 在处理什么”。

### A. 本机真实资源位置

- 游戏安装目录：
  - `C:\Program Files (x86)\37dldl_hsdj`
- 真实协议文件：
  - `C:\Program Files (x86)\37dldl_hsdj\dldl_hsdj_Data\protocol\protocol.json`
- 真实 Lua 目录：
  - `C:\Program Files (x86)\37dldl_hsdj\dldl_hsdj_Data\luascript\sourcelua`

### B. Lua `.bytes` 的真实处理方式

- `nk.cs -> nk.cob(...)`
  - 加载 `.bytes` 后会调用 `ke.yle(ref array, b)`
- `ke.cs`
  - `ke.yle(...)` / `ke.yld(...)` 是一套 XXTEA 风格的字节解密/加密逻辑

这说明：

- Lua `.bytes` 不是明文
- 也不是之前 `AssetBundleEncryptStream` 那套按长度异或
- 但可以稳定解密还原成 Lua 源码

### C. Lua Socket 主链路

从解密后的 Lua 可以直接确认：

- `Core.Engine.Net.Sockets.SocketManager`
  - `MessagePool.Inst_get().pidMessageMap = BeanMessageRegister.RegisterBean()`
  - `F_SendMsg(self, pSendInfo)` 用 `pSendInfo:getId()` 发包
  - `ReceiveSocketMessage(...)` 会按 `proId` 取消息对象，再调用 `msg:read()`
  - `SendMsgHandle(self, msg)` 最终走 `MessagePool.Inst:F_SendHandler(msg:getId(), msg)`
- `Core.Engine.Net.Sockets.MessagePool`
  - `F_Register(messageClass, handlerClass)` 里会读取 `messageClass:getId()`
  - 调 `SocketBridge.RegisterLuaPro(id)` 注册 Lua 消息号
- `Core.Engine.Net.Sockets.LuaSocket`
  - `F_Send(self, proId)` 最终调用 `SocketBridge.F_Send(proId, self.isMainSocket)`

### D. 自动回声消息

`SocketManager.bytes` 中还有一段关键逻辑：

- 动态构造 `GameSystem.Game.Message.user.ReqPlayerEcho`
- 把 `_ReqPlayerEcho.messageId = proId`
- 再回发给服务端

因此可以明确：

- `121 = ReqPlayerEcho`
- 这不是推测，而是线上 Lua 真实在用的消息

## 5.9 已导出的消息表

为了后续直接按表做服务端，我已经导出了 3 份机器可读文件：

- 完整 Lua 消息号表：
  - `E:\han\tools\frida\dumps\lua_message_ids.csv`
  - 共 `5002` 条
  - 字段：`Id, Kind, Name, Module, Path`
- Bean/Vo 注册表：
  - `E:\han\tools\frida\dumps\bean_message_register.csv`
  - 共 `959` 条
  - 字段：`Id, Name, Module, ClassPath`
- 重复消息号清单：
  - `E:\han\tools\frida\dumps\lua_message_id_duplicates.csv`
  - 共 `48` 个重复 `Id`

## 5.10 已确认的业务号段

下面这些号段，已经可以从解密后的 Lua 类名直接确认业务归属：

### A. 登录/通知/账号基础段

- `82-85`
  - `notification`
- `101-121`
  - `user`
  - 例：
    - `101 ReqAccountLogin`
    - `104 ReqUpdateProtocol`
    - `105 ResAccountLogin`
    - `108 ResUpdateProtocol`
    - `121 ReqPlayerEcho`

### B. 地图/移动段

- `201-299`
  - `map`
  - 例：
    - `201 ReqMapJump`
    - `202 ResMapJump`
    - `203 ResMapEnter`
    - `207 ReqMapRun`
    - `216 ReqMapStop`
    - `299 ReqMapMagic`

### C. 玩家资料段

- `601-699`
  - `player`
  - 例：
    - `602 ResMyPlayerInfo`
    - `603/604 ReqPlayerHeart / ResPlayerHeart`
    - `611 ResPlayerBriefInfo`
    - `620/621 ReqChangeName / ResChangeName`
    - `638/639 ReqCreateRole / ResCreateRole`

### D. 排行段

- `1501+`
  - `rank` / `centerrank`
  - 例：
    - `1501 ReqRankQuery`
    - `1502 ResRankQuery`
    - `1901 ReqCenterRankQuery`
    - `1902 ResCenterRankQuery`

### E. 聊天/语音段

- `2501-2545`
  - `gchat`
  - 例：
    - `2501 ReqChat`
    - `2502 ResChat`
    - `2503 ReqVoiceChat`
    - `2504 ResVoiceChat`
    - `2505 ReqVoiceChatPlay`
    - `2507 ReqVoiceChatTextAppend`
    - `2508 ResVoiceChatTextAppend`
    - `2518 ResChatInfo`
    - `2538 ResChatHistory`

### F. 邮件段

- `2701-2711`
  - `mail`

### G. 好友段

- `4101-4142`
  - `friend`

### H. 拍卖行段

- `4201-4227`
  - `auctionhouse`

### I. 公会段

- `4301+`
  - `guild`

### J. 组队段

- `6201+`
  - `team`

## 5.11 `protocol.json`、Bean 表、Lua 类三者关系

现在已经可以把 3 层关系串起来：

1. `protocol.json`
   - 决定“消息号对应什么字段类型结构”
2. `BeanMessageRegister`
   - 决定“某个 `mid` 对应哪个 Lua Bean/Vo 类”
3. Lua 消息类 `getId()`
   - 决定“请求/响应消息自身的业务名字”

所以你现在已经可以做到：

- 先从 `lua_message_ids.csv` 找 `Req/Res` 名称
- 再从 `bean_message_register.csv` 找嵌套 Bean/Vo
- 最后结合 `protocol.json` 的字段类型把结构补齐

## 5.12 第二层字段签名导出

这一轮我继续把“消息号 -> 字段骨架”也批量抽出来了，直接可以给服务端建包体结构。

新增导出文件：

- 核心业务消息字段表：
  - `E:\han\tools\frida\dumps\lua_message_fields_core.csv`
  - 覆盖 `user/player/notification/map/gchat/mail/friend/guild/auctionhouse/team`
  - 共 `324` 个 `Req/Res`
  - 共 `634` 条字段记录
- 核心业务消息签名表：
  - `E:\han\tools\frida\dumps\lua_message_signatures_core.csv`
  - 每条消息压缩成一行签名，便于先搭服务端 DTO
- 核心 Bean/Vo 字段表：
  - `E:\han\tools\frida\dumps\lua_bean_fields_core.csv`
  - 共 `52` 个 Bean/Vo
- 核心 Bean/Vo 签名表：
  - `E:\han\tools\frida\dumps\lua_bean_signatures_core.csv`

这些表相比单纯看 `protocol.json` 有两个明显优势：

- 有 Lua 字段名，不只是“第 1 个字段是 int、第 2 个字段是 string”
- 大量字段带有中文注释，可以直接帮助理解业务语义

## 5.13 已还原的核心消息骨架

下面这些已经不是“只知道消息号”，而是能直接写出服务端包结构。

### A. 登录

- `101 ReqAccountLogin`
  - `serverId:int`
  - `account:string`
  - `languageCode:string`
  - `skipInitStory:bool`
  - `mainCity:bool`
- `105 ResAccountLogin`
  - `roleVo:SelectRoleVo`
  - `create:bool`
  - `reLoginToken:string`
- `104 ReqUpdateProtocol`
  - `protocolVersion:string`
- `108 ResUpdateProtocol`
  - `protocolVersion:string`
  - `protocolJson:string`
- `121 ReqPlayerEcho`
  - `messageId:short`

### B. 地图

- `201 ReqMapJump`
  - `hitBlock:bool`
  - `current:PointBean`
  - `playerId:long`
- `203 ResMapEnter`
  - `mapModel:int`
  - `lineId:int`
  - `x:int`
  - `y:int`
  - `z:int`
  - `directionX:int`
  - `directionY:int`
  - `directionZ:int`
  - `dungeon:bool`
- `207 ReqMapRun`
  - `current:PointBean`
  - `destination:PointBean`
  - `playerId:long`
- `225 ResMapVisibleObjects`
  - `newPlayers:List<OtherPlayerBean>`
  - `newMonsters:List<?>`
  - `newNpcs:List<?>`
  - `itemMapBeans:List<?>`
  - `disappears:List<VisibleObjectDisappearBean>`

### C. 聊天

- `2501 ReqChat`
  - `chatType:int`
  - `targetId:long`
  - `noticeId:int`
  - `clientLink:string`
  - `stringParams:List<string>`
  - `hideParams:List<string>`
  - `intParams:List<int>`
  - `items:List<ChatItemBean>`
  - `param:string`
  - `playerList:List<long>`
  - `shareItems:List<ItemMuseumBean>`
  - `faceEmoji:int`
  - `lineup:ItemKeyValueBean`
- `2502 ResChat`
  - `chatType:int`
  - `playerInfo:ChatPlayerBean`
  - `targetInfo:ChatPlayerBean`
  - `chatBean:ChatBean`
  - `shareItems:List<ItemMuseumBean>`
  - `lineup:LineupReferenceBean`
- `2503 ReqVoiceChat`
  - `chatType:int`
  - `targetId:long`
  - `duration:short`
  - `voiceDataUrl:string`
  - `content:string`
  - `voiceType:byte`
  - `param:string`
- `2518 ResChatInfo`
  - `offlineList:List<PrivateChatOfflineBean>`
  - `playerInfo:ChatPlayerBean`
- `2538 ResChatHistory`
  - `resChatList:List<ResChat>`

### D. 邮件

- `2701 ReqMailInfo`
  - 空包
- `2702 ResMailInfo`
  - `infos:List<MailBean>`
- `2705 ReqMailRead`
  - `mailId:long`
- `2707 ReqMailReward`
  - `mailIds:List<long>`
- `2709 ReqMailRemove`
  - `mailIds:List<long>`

### E. 好友

- `4109 ReqFriendApply`
  - `applyId:long`
- `4110 ReqFriendPanel`
  - 空包
- `4122 ResFriendPanel`
  - 见 `lua_message_signatures_core.csv`

### F. 公会

- `4301 ReqGuildList`
  - 空包
- `4302 ResGuildList`
  - `guilds:List<GuildBean>`
- `4303 ReqGuildCreate`
  - `name:string`
  - `badge:int`
  - `notice:string`
- `4319 ResGuildDetail`
  - 见 `lua_message_signatures_core.csv`

### G. 拍卖行

- `4201 ReqAuctionHousePanel`
  - `auctionType:int`
  - `type:int`
  - `subType:int`
- `4221 ReqAuctionHousePaging`
  - `auctionType:int`
  - `type:List<int>`
  - `subType:int`
  - `orderType:int`
  - `reverseOrder:bool`
  - `startIndex:int`
  - `endIndex:int`
- `4222 ResAuctionHousePaging`
  - `auctionType:int`
  - `startIndex:int`
  - `endIndex:int`
  - `total:int`
  - `items:List<AuctionBean>`

### H. 组队

- `6201 ReqTeamCreate`
  - `type:int`
  - `targetId:int`
  - `param:string`
- `6207 ResTeamInfo`
  - `teamVo:TeamVo`
  - `update:bool`
- `6214 ResTeamList`
  - `type:int`
  - `dungeonId:int`
  - `teams:List<TeamVo>`
- `6218 ResReceiveTeamInvite`
  - `teamId:long`
  - `inviteTime:long`
  - `type:int`
  - `dungeonId:int`
  - `miniVo:PlayerMiniVo`

## 5.14 已还原的核心 Bean/Vo

下面这些嵌套结构已经能直接支撑服务端返回体设计：

- `PointBean`
  - `x:int`
  - `y:int`
  - `z:int`
- `ChatBean`
  - `noticeId:int`
  - `clientLink:string`
  - `stringParams:List<string>`
  - `intParams:List<int>`
  - `hideParams:List<string>`
  - `itemInfos:ItemMuseumBean`
  - `param:string`
  - `playerNameParams:List<PlayerNameBean>`
  - `faceEmoji:int`
  - `sendMsgTime:long`
- `ChatPlayerBean`
  - `nameHeadBean:PlayerNameHeadBean`
  - `playerId:long`
  - `name:string`
  - `headFrame:int`
  - `level:int`
  - `server:int`
  - `serverName:string`
  - `vipLevel:int`
  - `vipShow:bool`
  - `appearance:int`
  - 以及若干称号/外观字段
- `MailBean`
  - `id:long`
  - `title:MailGlobalBean`
  - `content:MailGlobalBean`
  - `type:byte`
  - `mailRead:bool`
  - `alreadyReward:bool`
  - `sendTime:long`
  - `overdueTime:long`
  - `itemMuseum:ItemMuseumBean`
  - `sender:PlayerNameHeadBean`
  - `senderGuildPosition:int`
  - `senderGuildGroupName:string`
  - `braveBackMail:bool`
- `GuildBean`
  - `id:long`
  - `name:string`
  - `badge:int`
  - `level:int`
  - `members:int`
  - `presidentId:long`
  - `presidentName:string`
  - `minLevel:int`
  - `minScore:int`
  - `declaration:string`
  - `presidentDeclaration:string`
  - `notice:string`
  - `expiredMaintenanceDay:int`
  - `forbidEnterTimestamp:long`
- `AuctionBean`
  - `auctionType:int`
  - `itemBean:ItemMuseumBean`
  - `startTime:long`
  - `endTime:long`
  - `bidTimes:int`
  - `state:byte`
  - `my:bool`
  - `paid:int`
- `TeamVo`
  - `id:long`
  - `type:int`
  - `dungeonId:int`
  - `freedomApply:bool`
  - `fightPowerLimit:long`
  - `members:List<TeamMemberVo>`

## 5.15 当前已识别出的核心重复号

在核心模块里，已经确认至少有两组重复号：

- `608`
  - `ResChangeNameCount`
  - `ResExchangeCodeReward`
- `6203`
  - `ReqCanInviteList`
  - `ReqTeamAgree`

这意味着服务端实现时需要保留一层“消息号到真实业务处理器”的弹性，不能盲目假设 `msgId` 全局唯一。

## 5.16 高频包递归展开

这一轮又继续把 `guild/gchat/team/mail` 的高频包往下递归展开了一层，新增文件：

- `E:\han\tools\frida\dumps\lua_hot_packets_expanded.csv`
  - 高频根消息的递归路径表
- `E:\han\tools\frida\dumps\lua_hot_packets_expanded_summary.csv`
  - 每个根消息展开了多少条路径
- `E:\han\tools\frida\dumps\lua_type_signatures_all.csv`
  - 全量非 `Req/Res` 类型签名
- `E:\han\tools\frida\dumps\lua_type_fields_all.csv`
  - 全量非 `Req/Res` 类型字段表
- 专门说明文档：
  - `E:\han\tools\frida\dumps\guild_chat_team_mail_nested_protocol.md`

其中最有价值的结果：

- `ResGuildDetail`
  - 已经能展开到 `GuildMemberBean -> PlayerNameHeadBean -> PlayerNameBean`
- `ResChatInfo`
  - 已经能展开到 `PrivateChatPlayerBean -> PrivateChatOfflineBean -> ChatBean / PrivateChatVoiceBean`
- `ResTeamInfo`
  - 已经能展开到 `TeamVo -> TeamMemberVo -> PlayerMiniVo -> PlayerNameHeadBean`
- `ResMailInfo`
  - 已经能展开到 `MailBean -> MailGlobalBean / PlayerNameHeadBean`

为了避免被卡牌/装备子系统淹没，当前递归对以下重型容器做了截断：

- `ItemMuseumBean`
- `CardBean`

这更适合先实现主流程服务端，再回头补道具/卡牌细节。

## 5.17 ItemMuseumBean 链路

这一轮继续沿着 `ItemMuseumBean` 往下深挖，新增文件：

- `E:\han\tools\frida\dumps\item_museum_chain_protocol.md`
- `E:\han\tools\frida\dumps\item_museum_reachable_types.csv`
- `E:\han\tools\frida\dumps\item_museum_dependency_edges.csv`
- `E:\han\tools\frida\dumps\item_museum_unresolved_types.csv`
- `E:\han\tools\frida\dumps\item_museum_full_paths.csv`
- `E:\han\tools\frida\dumps\item_museum_branch_completion.csv`
- `E:\han\tools\frida\dumps\item_museum_slots.csv`
- `E:\han\tools\frida\dumps\item_museum_direct_children.csv`
- `E:\han\tools\frida\dumps\item_museum_usage_paths.csv`
- `E:\han\tools\frida\dumps\item_museum_cards_soulrings_paths.csv`

关键结论：

- `ItemMuseumBean` 不是“一个道具”，而是“共享附件容器”
- 邮件附件、聊天分享会直接用它
- 公会奖励不完全用它，很多地方其实走：
  - `ItemKeyValueBean`
  - `GuildActivationRewardBean`

其中已经可直接编码的轻量子类型包括：

- `ItemBean`
- `ItemIconBean`
- `HiddenWeaponVo`
- `SoulGuideVo`
- `GodBoneBean`
- `GodHoodBean`
- `DivineArtifactGemBean`
- `SoulCoreVo`
- `SoulEddyVo`
- `MonsterOriginBean`
- `GodMonsterBean`
- `GodMentalPieceBean`

重量级分支包括：

- `SoulRingBean`
- `SoulBoneVo`
- `GodEquipmentBean`
- `DivineArtifactBean`
- `CardBean`

所以当前最建议的实现顺序是：

1. 邮件附件先支持 `items + icons`
2. 聊天分享先支持 `ChatItemBean + ItemMuseumBean`
3. 公会奖励先支持 `ItemKeyValueBean + GuildActivationRewardBean`
4. 后续再深挖 `SoulRing/Card/GodEquipment`

补充结论：

- 从 `ItemMuseumBean` 出发递归可达的类型总数是 `75`
- 依赖边总数是 `100`
- 未解析类型数是 `0`

也就是说，当前这条链在“类型结构”层面已经没有遗漏。

## 6. 加密、压缩、混淆相关

## 6.1 发现的“网络相关”签名/压缩

### MD5 签名

统一工具：

- `MU\Tool\bls.cs`
- `bls.jph(string)` = `MD5(UTF8(input)).lowerhex`

在以下接口里被使用：

- 扫码登录
- 获取二维码
- 查询扫码状态
- 预登录人数
- 个推绑定
- GM 登录服查询
- 错误日志文件上传

### GZip 解压

- `MU\Common\bma.cs`
- `bma.jum(byte[])`

用途：

- 服务器列表 `isZip=true` 时解压返回内容

## 6.2 没发现的东西

在当前 C# 网络链路里，没有发现：

- AES 请求体加密
- RSA 密钥交换
- HMAC
- 自定义对称流加密
- WebSocket

## 6.3 看到但不属于服务端接口加密

### AssetBundle 本地 XOR

- 文件：`AssetBundleEncryptStream.cs`
- 逻辑：
  - `key = fileLength % 100 + 1`
  - 读取时逐字节异或

这个是本地资源文件读取混淆，不是 HTTP/Socket 的线上协议加密。

## 6.4 HTTPS 风险点

`bkg.jax(...)` 中：

- 如果是 `https`
- `ServerCertificateValidationCallback` 直接返回 `true`

也就是：

- 客户端不校验证书真伪
- 自建服务端时，哪怕是自签证书，客户端大概率也会接受

## 7. 你要自己开发服务端时，最少要补哪些东西

## 7.1 如果只想先跑通登录和选服

优先实现：

1. `client/login/guide`
2. `client/main/servers`
3. `client/main/recommend`
4. `client/main/roles`
5. `client/main/zones`
6. `client/login/check`
7. `client/notice`

再补：

8. 点击流上报
9. 日志上报
10. 扫码登录相关

## 7.2 如果想跑通游戏主流程

至少还要实现：

1. TCP Socket 服务
2. `104 -> 108` 握手
3. 一份客户端兼容的 `protocol.json`
4. Lua 层实际会发起的业务消息号与字段结构

## 7.3 当前最大的缺口

这一步继续深挖后，最大的缺口已经不是“拿不到 Lua/协议文件”，而是：

- 服务端真实业务规则
- 各请求的返回时机、错误码、状态机
- 跨模块 Bean 的更深层嵌套，有些仍需要继续顺着 Lua 类往下追
- 少量重复消息号到底是复用、灰度兼容还是历史遗留

也就是说，现在已经可以按消息号和字段名把服务端 DTO/协议骨架搭出来，但还不能只靠客户端 100% 恢复完整业务规则。

## 8. 高价值实现建议

如果你的目标是“按客户端接口先把服务端雏形搭出来”，建议分 3 步：

### 第一步：平台 HTTP

先做：

- 服务器列表
- 公告
- 登录校验
- 点击流/日志上报空实现

这一步最容易验证。

### 第二步：资源/CDN

准备：

- `ver.txt`
- 各类版本描述文件
- `protocol/protocol.json`
- 支持断点续传的静态文件服务

### 第三步：Socket

先只实现：

- 建连
- 104/108
- `121 ReqPlayerEcho`
- `201-299` 地图基础段
- `601-699` 玩家基础段
- `2501-2545` 聊天/语音段，如果你要先支持社交

真正开始写包结构时，优先参考：

- `lua_message_signatures_core.csv`
- `lua_bean_signatures_core.csv`
- `lua_message_fields_core.csv`

然后再按 `lua_message_ids.csv` 的模块顺序继续补业务消息。

## 9. 我对这份分析的置信度

高置信：

- HTTP 路径、方法、参数拼接方式
- MD5 签名算法
- 服务器列表 GZip 逻辑
- Socket 帧结构的大框架
- 104/108 握手
- 2503/2506/2507 字段结构
- Lua `.bytes` 的 XXTEA 风格解密逻辑
- `5002` 条 Lua 消息类 `getId()` 抽取结果
- `959` 条 Bean 注册表映射
- `324` 个核心 `Req/Res` 的字段签名抽取结果
- `52` 个核心 Bean/Vo 的字段签名抽取结果
- 登录/地图/玩家/聊天/邮件/好友/拍卖行/公会等主号段归属

中等置信：

- `299` 的业务语义
- 2503/2506/2507 的精确产品语义
- 少量重复消息号的真实复用关系
- 部分字段注释缺失时的人类语义解释

低置信/当前无法仅靠 C# 确认：

- `sign` 参数在服务器列表/登录校验中的生成规则
- 服务端返回 JSON 的完整字段定义
- 只靠 `protocol.json` 无法恢复的字段名

## 10. 关键源码位置

- `E:\han\tools\frida\dumps\Assembly-CSharp\LuaBridge\Login\GameLoginBridge.cs`
- `E:\han\tools\frida\dumps\Assembly-CSharp\Core\Net\Http\bkg.cs`
- `E:\han\tools\frida\dumps\Assembly-CSharp\Core\Net\Sockets\SocketManager.cs`
- `E:\han\tools\frida\dumps\Assembly-CSharp\Core\Net\Sockets\bjx.cs`
- `E:\han\tools\frida\dumps\Assembly-CSharp\Core\Net\bjq.cs`
- `E:\han\tools\frida\dumps\Assembly-CSharp\Core\Net\bjw.cs`
- `E:\han\tools\frida\dumps\Assembly-CSharp\Core\Net\bjs.cs`
- `E:\han\tools\frida\dumps\Assembly-CSharp\Core\Net\Sockets\bjv.cs`
- `E:\han\tools\frida\dumps\Assembly-CSharp\Core\Net\CMessage\bka.cs`
- `E:\han\tools\frida\dumps\Assembly-CSharp\Core\Net\CMessage\bkb.cs`
- `E:\han\tools\frida\dumps\Assembly-CSharp\Core\Net\CMessage\bkc.cs`
- `E:\han\tools\frida\dumps\Assembly-CSharp\Core\Net\CMessage\bkd.cs`
- `E:\han\tools\frida\dumps\Assembly-CSharp\Core\Net\CMessage\bke.cs`
- `E:\han\tools\frida\dumps\Assembly-CSharp\Core\Net\CMessage\bkf.cs`
- `E:\han\tools\frida\dumps\Assembly-CSharp\MU\Common\bma.cs`
- `E:\han\tools\frida\dumps\Assembly-CSharp\MU\Tool\bls.cs`
- `E:\han\tools\frida\dumps\Assembly-CSharp\MU\Manager\bnu.cs`
- `E:\han\tools\frida\dumps\Assembly-CSharp\MU\GameLogic\GameResDownLoad\bmu.cs`
- `E:\han\tools\frida\dumps\Assembly-CSharp\MU\GameLogic\GameResDownLoad\bmz.cs`


