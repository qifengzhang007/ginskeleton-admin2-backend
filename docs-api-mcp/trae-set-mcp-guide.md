### trae  编辑器配置本项目后端接口 mcp 指南

####  1、首先，打开 TRAE —— 设置 ——MCP —— 添加(手动添加) —— 将如下json字符串复制进去即可。  
####  2、复制 json 内容前，由于每个人的项目路径不同，需要修改以下路径：  

```edit

--command // 表示mcp可执行文件路径
E:/project2025/gin-skeleton-admin2-backend/docs-api-mcp/docs-api-mcp.exe  // 该路径是我电脑的mcp可执行文件路径

@args1
--docs-dir // 表示后端文档目录路径
E:/project2025/gin-skeleton-admin2-backend/docs-api  // 该路径是我电脑的项目文档目录路径

@args2
--go // 表示go语言可执行文件路径
D:/Go/bin/go.exe  // 该路径是我电脑的go语言可执行文件路径

```

####  3、按照以上要求将路径替换以后，复制json字符串到TRAE中即可。

```json

{
  "mcpServers": {
    "gs2-admin-mcp-api": {
       "command": "E:/project2025/gin-skeleton-admin2-backend/docs-api-mcp/docs-api-mcp.exe",
      "args": [
        "--docs-dir",  "E:/project2025/gin-skeleton-admin2-backend/docs-api",
        "--go", "D:/Go/bin/go.exe"
      ]
    }
  }
}

```


####  4、多个项目同时开发，mcp配置示例： 
```json
{
  "mcpServers": {
    "gs2-admin-mcp-api": {
      "command": "D:/tools/docs-api-mcp/docs-api-mcp.exe",
      "args": ["--docs-dir", "F:/OpenSource/gin-skeleton-admin2-backend/docs-api", "--go", "D:/Go/bin/go.exe"]
    },
    "crm-admin-mcp-api": {
      "command": "D:/tools/docs-api-mcp/docs-api-mcp.exe",
      "args": ["--docs-dir", "F:/OpenSource/crm-backend/docs-api", "--go", "D:/Go/bin/go.exe"]
    },
    "erp-admin-mcp-api": {
      "command": "D:/tools/docs-api-mcp/docs-api-mcp.exe",
      "args": ["--docs-dir", "F:/OpenSource/erp-backend/docs-api", "--go", "D:/Go/bin/go.exe"]
    }
  }
}
```

####  5、如果 mcp 配置后，相关的路径参数出现了变化，请通过 trae 配置界面卸载、重新添加即可。
