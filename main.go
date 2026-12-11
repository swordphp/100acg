package main

import (
    "flag"
    "fmt"
    "log"
    "os"
    "strings"

    "github.com/gin-gonic/gin"
    "happyblog/controller"
    lib "happyblog/library"
    "happyblog/middleware"
    "happyblog/migration"
    "happyblog/router"
)

func main() {
    // 已安装则加载配置并完成运行期初始化(连库/存储/缓存)
    var conf map[string]string
    installed := lib.IsInstalled()
    if installed {
        var err error
        conf, err = lib.LoadConfig()
        if err != nil {
            log.Fatalf("加载配置失败: %v", err)
        }
        if err := controller.Bootstrap(conf); err != nil {
            log.Fatalf("初始化失败: %v", err)
        }
    }

    // 一次性迁移:把七牛对象复制到 R2,并改写数据库里的图片地址
    if len(os.Args) > 1 && os.Args[1] == "migrate-r2" {
        if !installed {
            log.Fatal("尚未安装,无法迁移")
        }
        fs := flag.NewFlagSet("migrate-r2", flag.ExitOnError)
        dryRun := fs.Bool("dry-run", false, "只列出对象,不写入 R2、不改数据库")
        noSwitch := fs.Bool("no-switch", false, "迁移后不自动把 storage.driver 切换为 r2")
        workers := fs.Int("workers", 4, "并发上传数")
        _ = fs.Parse(os.Args[2:])

        res, err := migration.MigrateToR2(conf, *dryRun, !*noSwitch, *workers)
        if err != nil {
            log.Fatalf("迁移失败: %v", err)
        }
        fmt.Printf("迁移完成: 列出=%d 复制=%d 跳过=%d 失败=%d 字节=%d 数据库行=%d\n",
            res.Listed, res.Copied, res.Skipped, res.Failed, res.Bytes, res.DBRows)
        if len(res.FailedKs) > 0 {
            fmt.Println("失败对象: " + strings.Join(res.FailedKs, ", "))
            os.Exit(1)
        }
        return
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
