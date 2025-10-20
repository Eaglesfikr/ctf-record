SignIn:

转为jpg，放入steglvon，改变RGB，看到多个flag，一一尝试

<img src="WP.assets/write.jpg" alt="write" style="zoom: 25%;" /> <img src="WP.assets/write2.jpg" alt="write2" style="zoom:25%;" />

flag{M1sc_M4g1c1an_Of_W1re}

flag{$cr1p7_k1dd13_uwu}

flag{Misc_M4gician_Of_Wire}

flag{$crip7_kiddi3_uwu}

flag{from_pwn_imp0r7_ELF}

flag{from_pwn_Imp0r7_ELF}





WEB

```json
{"username":"Admin",
"password":"123",
"is_admin":"true"}
```



```json
{
  "cmd": "ls",
  "args": ["-la"]
}
```



C:\Users\wrwut>curl -v -X POST http://106.14.191.23:54717/login -H "Content-Type: application/json" -d "{\"username\":\"abc\",\"password\":\"123\"}"
Note: Unnecessary use of -X or --request, POST is already inferred.
*   Trying 106.14.191.23:54717...
* Connected to 106.14.191.23 (106.14.191.23) port 54717
* using HTTP/1.x
> POST /login HTTP/1.1
> Host: 106.14.191.23:54717
> User-Agent: curl/8.13.0
> Accept: */*
> Content-Type: application/json
> Content-Length: 35
>
* upload completely sent off: 35 bytes
< HTTP/1.1 401 Unauthorized
< Content-Type: text/plain; charset=utf-8
< X-Content-Type-Options: nosniff
< Date: Sat, 04 Oct 2025 15:30:23 GMT
< Content-Length: 20
<
invalid credentials
* Connection #0 to host 106.14.191.23 left intact





官方WP见：

> https://seusus.com/susctf-2025-official-writeup/

题目附件：

> https://github.com/susers/susctf-2025