# gin-skeleton-admin2 接口文档（api 入口）

> 推荐使用浏览器打开同目录下的 [index.html](index.html) 阅读（左侧树形导航，阅读体验更好）。

项目简介：gin-skeleton-admin2 企业项目(CMS管理系统、企业门户网站等)开发骨架的后端api接口部分

MCP 名称：GS22ApiMcp-mcp-api  
数据生成时间：2026-11-26 20:39:31

## 0、项目介绍

> 本章内容来自 docs-api/api/project-intro.md（手动维护，重新生成时不会被覆盖）

# 项目介绍

> 本章为手动维护内容：请直接编辑 docs-api/api/project-intro.md，重新生成接口文档时不会被覆盖。

## 基本信息

- 项目名称：
- 项目版本：
- 维护人员：
- 最近更新：

## 项目简介

（请在此简要描述项目的业务背景、服务对象与核心功能）

## 技术栈

- 后端：Go + Gin + GORM
- 数据库：MySQL
- 中间件：Redis、RabbitMQ

## 快速开始

（请描述如何启动服务、登录账号获取方式、访问地址等）

## 注意事项

（其他需要阅读者了解的信息，如：授权流程、部署要求等）


## 一、接口授权说明

### 1.1 获取验证码

GET /captcha/  返回验证码 id 与图片地址，登录前必须先获取。

### 1.2 登录获取 token

POST /admin/users/login  表单：captcha_id、captcha_value、user_name、pass

### 1.3 请求携带 token

Header  Authorization: Bearer <token>，有效期 28800 秒

### 1.4 刷新 token

POST /admin/users/refreshtoken，过期后 86400 秒内可用旧 token 换新 token

### 1.5 接口权限

按用户所属组织机构节点 + 接口路径 + 请求方式校验（casbin），无权限返回 HTTP 405。

### 1.6 统一响应格式与错误码

`{"code":200,"msg":"Success","data":{}}`；200 成功、401 token 失效、405 无接口权限、400 参数校验失败。

## 1、root 

| 接口 | 方法 | 路径 | 说明 | 详情 |
| --- | --- | --- | --- | --- |
| GET | GET | / |  | [查看](root.md#get-) |
| router.GET("/index_show", (&api.Index{}).IndexShow… | GET | /public/*filepath |  | [查看](root.md#get-public-*filepath) |

## 2、portal router.Static("/storage/img", "./storage/img")   /…

| 接口 | 方法 | 路径 | 说明 | 详情 |
| --- | --- | --- | --- | --- |
| 创建一个websocket,如果ws需要账号密码登录才能使用，就写在需要鉴权的分组，这里暂定是开放式… | GET | /api/v1/portal/ws |  | [查看](portal.md#get-api-v1-portal-ws) |
| news 新闻列表 | GET | /api/v1/portal/news |  | [查看](portal.md#get-api-v1-portal-news) |

## 出参含义待补充清单

无，全部出参字段含义已补充。
