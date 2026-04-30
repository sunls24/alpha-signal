# alpha-signal P0 功能设计文档

## 0. 产品定位

`alpha-signal` 的长期产品目标是：用户不用持续盯盘，只需要设置观望股票或已持仓股票，平台自动监控行情、策略和风险，并在出现买入或卖出信号时通知用户。

后续产品会包含：

- 观望股票和持仓股票监控。
- 买入 / 卖出信号提醒。
- AI 辅助策略分析。
- 自动策略回测和优化。
- 单只股票的手动全面分析。

P0 不直接实现这些完整能力。P0 只先完成股票基础信息查询和最新行情查看，为后续信号、策略和分析模块打基础。

## 1. 目标

P0 只做一个最小可用的股票行情查看系统：

- 可以查看系统内已有股票。
- 可以按代码或名称搜索股票。
- 可以查看单只股票的基础信息和最新行情。
- 可以手动刷新单只股票行情。
- 行情刷新失败时保留并展示旧行情。

P0 不做用户系统、自选股、策略、回测、AI 分析、自动刷新、历史行情、持仓、通知提醒。

## 2. 核心模块

### 2.1 股票基础信息模块

股票基础信息表示系统认识的一只股票，不表示某个用户关注的股票。

P0 页面只读股票基础信息，不做 Web 端新增、编辑、删除。股票基础数据通过初始化数据、脚本导入或后续管理工具维护。

#### 数据表：`securities`

```text
id
market
symbol
name
created_at
updated_at
```

字段说明：

```text
id          系统内部股票 ID
market      市场，例如 CN / HK
symbol      股票代码，例如 600519 / 00700
name        股票名称，例如 贵州茅台 / 腾讯控股
created_at  创建时间
updated_at  更新时间
```

约束：

```text
unique(market, symbol)
```

`market` 表示市场，不表示具体交易所：

```text
CN  A股
HK  港股
```

P0 不设置 `exchange` 字段。后续如果行情源或业务需要区分上交所、深交所、港交所，再新增 `exchange`。

### 2.2 最新行情模块

行情模块保存每只股票最后一次成功获取到的最新行情。

P0 只保留一条行情，不保存历史行情。

#### 数据表：`quotes`

```text
security_id
price
change_amount
change_percent
quote_time
created_at
updated_at
```

字段说明：

```text
security_id      对应 securities.id，同时作为 quotes 主键
price            最新价格
change_amount    涨跌额
change_percent   涨跌幅，例如 1.25 表示 1.25%
quote_time       行情源返回的行情时间
created_at       该股票行情记录首次创建时间
updated_at       本系统最后一次成功更新行情的时间
```

约束：

```text
primary key(security_id)
```

不设置数据库外键约束。`quotes.security_id` 只作为逻辑关联字段，应用层通过它关联 `securities.id`。

## 3. 行情刷新规则

P0 只支持用户手动刷新，不做后台定时刷新。

刷新流程：

```text
用户点击刷新
后端读取 securities
后端调用行情源
如果成功：upsert quotes
如果失败：不更新 quotes
接口返回失败提示和数据库中已有旧行情
前端展示结果
```

失败处理：

- 刷新成功时，更新 `quotes`。
- 刷新失败时，不更新 `quotes`。
- 如果已有旧行情，继续展示旧行情。
- 如果没有旧行情，价格、涨跌额、涨跌幅显示 `-`。
- P0 不把失败状态写入数据库。
- P0 不记录失败原因到数据库。

行情实时性展示：

- 页面使用 `quotes.updated_at` 显示“系统最后成功更新时间”。
- 页面可根据当前时间和 `updated_at` 计算简单实时性文案。
- P0 建议只做前端展示，不把实时性状态落库。

建议展示文案：

```text
刚刚更新      updated_at 距当前时间较近
较早更新      updated_at 距当前时间较久
暂无行情      quotes 不存在
```

具体阈值 P0 可先简单设定：

```text
30 分钟内：刚刚更新
超过 30 分钟：较早更新
无 quotes：暂无行情
```

## 4. 行情数据接口边界

后端内部定义统一行情接口：

```text
getLatestQuote(security)
```

输入：

```text
id
market
symbol
name
```

输出：

```text
price
change_amount
change_percent
quote_time
```

P0 业务代码只依赖这个统一接口，不直接依赖具体行情源。

后续可以替换为免费行情源、券商行情源、付费行情源或模拟行情源。

## 5. Web 页面设计

P0 只做两个页面。

### 5.1 股票搜索 / 列表页

路径建议：

```text
/securities
```

页面元素：

- 搜索框。
- 市场筛选：全部 / A股 / 港股。
- 股票列表表格。

表格字段：

```text
市场
代码
名称
最新价
涨跌额
涨跌幅
行情时间
更新时间
实时性
操作
```

操作：

```text
查看详情
刷新行情
```

搜索范围：

- P0 只搜索本地 `securities` 表。
- 支持按 `symbol` 或 `name` 模糊搜索。
- 不做外部股票搜索、自动补全、联想推荐。

### 5.2 股票详情页

路径建议：

```text
/securities/:id
```

展示字段：

```text
市场
代码
名称
最新价
涨跌额
涨跌幅
行情时间
系统更新时间
实时性
```

操作：

```text
刷新行情
返回列表
```

刷新成功后展示新行情。刷新失败后展示旧行情，并提示：

```text
行情获取失败，当前显示上次成功更新的数据
```

## 6. API 设计

### 6.1 搜索股票

```http
GET /api/securities
```

查询参数：

```text
keyword     可选，搜索代码或名称
market      可选，CN / HK
page        可选，默认 1
page_size   可选，默认 20
```

返回示例：

```json
{
  "items": [
    {
      "id": 1,
      "market": "HK",
      "symbol": "00700",
      "name": "腾讯控股",
      "quote": {
        "price": 320.5,
        "change_amount": 2.5,
        "change_percent": 0.79,
        "quote_time": "2026-04-30T15:59:00+08:00",
        "updated_at": "2026-04-30T16:00:03+08:00"
      }
    }
  ],
  "total": 1
}
```

### 6.2 查看股票详情

```http
GET /api/securities/{id}
```

返回股票基础信息和数据库中已有的最新行情。

该接口不主动刷新行情。

### 6.3 刷新单只股票行情

```http
POST /api/securities/{id}/refresh-quote
```

成功返回：

```json
{
  "success": true,
  "message": "行情已更新",
  "quote": {
    "price": 320.5,
    "change_amount": 2.5,
    "change_percent": 0.79,
    "quote_time": "2026-04-30T15:59:00+08:00",
    "updated_at": "2026-04-30T16:00:03+08:00"
  }
}
```

失败返回：

```json
{
  "success": false,
  "message": "行情获取失败，当前显示上次成功更新的数据",
  "quote": {
    "price": 318.0,
    "change_amount": 1.2,
    "change_percent": 0.38,
    "quote_time": "2026-04-30T14:30:00+08:00",
    "updated_at": "2026-04-30T14:30:05+08:00"
  }
}
```

如果数据库中没有旧行情，失败返回：

```json
{
  "success": false,
  "message": "行情获取失败，暂无可展示行情",
  "quote": null
}
```

## 7. 最小业务流程

### 7.1 搜索股票流程

```text
用户输入关键词
前端请求 /api/securities
后端查询 securities
后端左关联 quotes
返回股票列表和已有行情
前端展示
```

### 7.2 查看详情流程

```text
用户打开详情页
前端请求 /api/securities/{id}
后端查询 securities
后端读取 quotes
返回股票基础信息和已有行情
前端展示
```

### 7.3 手动刷新行情流程

```text
用户点击刷新行情
前端请求 /api/securities/{id}/refresh-quote
后端读取 securities
后端调用行情接口
成功：写入或更新 quotes
失败：不更新 quotes
后端读取当前 quotes
返回刷新结果
前端展示提示和行情
```

## 8. P0 验收标准

P0 完成后应满足：

1. 可以查看本地股票库中的 A股 / 港股股票。
2. 可以按股票代码或名称搜索股票。
3. 可以查看单只股票基础信息。
4. 可以查看数据库中已有的最新行情。
5. 可以手动刷新单只股票行情。
6. 刷新成功后，`quotes` 表被写入或更新。
7. 刷新失败后，`quotes` 表不被更新，页面继续显示旧行情。
8. 没有行情数据时，页面显示 `-` 或 `暂无行情`，不报错。
9. `quotes.security_id` 不设置数据库外键约束，只在应用层做逻辑关联。
10. 行情获取逻辑通过统一接口封装，后续可替换数据源。

## 9. 后续扩展方向

P0 后续可按顺序扩展：

1. 后台自动刷新行情。
2. 股票自选池。
3. 全局策略模块。
4. 策略回测模块。
5. AI 策略解释。
6. 交易提醒。
7. 持仓记录。
8. 用户系统。

P0 不提前实现这些能力，只保证股票基础信息、最新行情和行情接口边界足够清晰。
