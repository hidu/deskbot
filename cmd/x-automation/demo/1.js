log("hello")
bot.PlayDingDong()

s=bot.Screen(0)
img=s.Capture().SaveAuto()
f1=s.Find("f1.png")
if (f1){
    bot.Log("f1=",f1.Ok(),"Pos=",f1.Pos)
    f1.Click2()
    pos=f1.Center()
    s.CaptureCenter(pos.X,pos.Y,100,100).SaveAuto()
}else{
    log("f1 not found")
}

b1=s.Exists("f1.png")
log("b1=",b1)

f2=s.FindWait(3000,"f2.png")
if(f2){
    log("find f2")
    f2.Click()
    bot.KB.Type("hello")
}else{
    log("f2 not found")
}

err=bot.Exec("ping","www.163.com")