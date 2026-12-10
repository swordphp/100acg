package main

import (
    "log"
    "os"

    "github.com/gin-gonic/gin"
    "happyblog/controller"
    lib "happyblog/library"
    "happyblog/middleware"
    "happyblog/router"
)

func main() {
    // 已安装则加载配置并完成运行期初始化(连库/存储/缓存)
    if lib.IsInstalled() {
        conf, err := lib.LoadConfig()
        if err != nil {
            log.Fatalf("加载配置失败: %v", err)
        }
        if err := controller.Bootstrap(conf); err != nil {
            log.Fatalf("初始化失败: %v", err)
        }
    }

    r := gin.Default()
    // 静态资源/接口响应 gzip 压缩,显著降低经 frp 隧道的首屏流量
    r.Use(middleware.Gzip())
    // 部署在 frp 反向代理后面,不信任任何代理头,避免伪造客户端 IP
    _ = r.SetTrustedProxies(nil)

    router.StaticRouter(r)        //读者上传的文件(本地磁盘 ./assets)
    router.InstallRouter(r)       //安装向导接口(未安装也可用)
    router.AdminRouter(r)         //后台 JSON 接口 /admin/api
    router.ApiRouter(r)           //读者端公开接口 /api
    router.SpaRouter(r, distFS)   //前端 SPA(读者端+管理端),放在最后兜底

    //监听地址:端口默认 8888,可用 PORT 覆盖;设置 HOST 可只绑定指定网卡(如 127.0.0.1)
    port := os.Getenv("PORT")
    if port == "" {
        port = "8888"
    }
    host := os.Getenv("HOST")
    addr := ":" + port
    if host != "" {
        addr = host + ":" + port
    }
    r.Run(addr)
}
