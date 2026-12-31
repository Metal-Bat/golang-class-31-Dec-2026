<div dir="rtl">

# تمرین · پروژه را به یک API کامل CRUD تبدیل کنید

[English](en.md) · [قرارداد API](openapi.json)

در کلاس Party Wall را در پوشهٔ [<code dir="ltr">web/</code>](../web) ساختیم و تقریباً همهٔ کد در یک فایل <code dir="ltr">main.go</code> بود. حالا پروژه را کامل کنید: یک **API کاربران** اضافه کنید که بتواند کاربر بسازد، بخواند، تغییر دهد و حذف کند. کد را به چند پکیج تقسیم کنید و برایش تست بنویسید.

## قوانین

1. **برای کد نوشتن از هوش مصنوعی استفاده نکنید.** فقط برای جستجو و یادگیری مجاز است.
2. **هر جا لازم بود کمک بخواهید.**
3. **از سؤال پرسیدن نترسید.** هیچ سؤالی بیش از حد ساده نیست.
4. **Go و Git را یاد بگیرید.** هدف اصلی همین است و از تمام کردن همهٔ بخش‌ها مهم‌تر است.

## شروع

به [Go](https://go.dev/dl/) نسخهٔ 1.22 یا جدیدتر و [Git](https://git-scm.com/downloads) نیاز دارید. کل تمرین را در **مخزن خودتان** انجام می‌دهید.

1. اگر حساب ندارید، یک حساب رایگان در [GitHub](https://github.com/signup) یا [GitLab](https://gitlab.com/users/sign_up) بسازید.
2. یک مخزن جدید و **خالی** با نام <code dir="ltr">users-api</code> بسازید. آنجا README، مجوز یا <code dir="ltr">.gitignore</code> اضافه نکنید.
3. ورود Git را تنظیم کنید. رمز حساب برای <code dir="ltr">git push</code> کار نمی‌کند؛ از کلید SSH یا access token استفاده کنید ([GitHub](https://docs.github.com/en/authentication)، [GitLab](https://docs.gitlab.com/user/ssh/)). هیچ‌وقت توکن یا رمز را در کد یا commit نگذارید.
4. خودتان را به Git معرفی کنید. این نام و ایمیل در همهٔ commitها دیده می‌شود.

</div>

```bash
git config --global user.name "YOUR NAME"
git config --global user.email "YOUR_EMAIL"
```

<div dir="rtl">

5. کد کلاس را کپی کنید و به مخزن خودتان push کنید. اگر از GitLab استفاده می‌کنید، در آدرس <code dir="ltr">gitlab.com</code> بنویسید. اگر کلید SSH دارید، آدرس SSH را از صفحهٔ مخزن خودتان بردارید.

</div>

```bash
git clone https://github.com/Metal-Bat/golang-class-31-Dec-2026.git users-api
cd users-api
git remote rename origin class
git remote add origin https://github.com/YOUR_ACCOUNT/users-api.git
git remote -v
git push -u origin main
```

<div dir="rtl">

حالا <code dir="ltr">origin</code> مخزن شما و <code dir="ltr">class</code> کد کلاس است. مخزن خود را در مرورگر باز کنید و ببینید فایل‌ها آنجا هستند. بعد پروژه را اجرا کنید:

</div>

```bash
cd web
go test ./...
go run .
```

<div dir="rtl">

داخل <code dir="ltr">web/</code> کار کنید. به <code dir="ltr">web/steps/</code> دست نزنید تا بتوانید به مرحله‌های کلاس برگردید. بعد از هر بخش کوچکی که کار کرد، commit و push کنید:

</div>

```bash
git status
git add FILE_NAME
git commit -m "Add user validation"
git push
```

<div dir="rtl">

## بخش‌های اجباری

### ۱. کد را به چند پکیج تقسیم کنید

الان همه چیز در پکیج <code dir="ltr">main</code> است. به هر پکیج فقط یک وظیفه بدهید. این یک ساختار پیشنهادی است. اگر بتوانید دلیلش را توضیح دهید، ساختار دیگری هم قبول است:

</div>

```text
web/
  main.go              only reads settings, connects the parts and starts the server
  internal/wall/       the Party Wall pages from class
  internal/user/       the User type, validation and the Store interface
  internal/memory/     a Store that keeps users in memory
  internal/httpapi/    routes, handlers and JSON
```

<div dir="rtl">

- [ ] به جای سرور دست‌ساز خودمان از <code dir="ltr">net/http</code> استفاده کنید. ببینید چه کارهایی را برای شما انجام می‌دهد که ما دستی نوشتیم.
- [ ] صفحه‌های Party Wall هنوز کار کنند: <code dir="ltr">/</code> و <code dir="ltr">/style.css</code> و <code dir="ltr">/app.js</code> و <code dir="ltr">/coffee</code> و <code dir="ltr">/say</code> و <code dir="ltr">/clap</code>.
- [ ] در <code dir="ltr">main</code> کد اعتبارسنجی، ذخیره‌سازی یا handler نباشد.
- [ ] handlerها از اینترفیس <code dir="ltr">Store</code> استفاده کنند، نه از یک store مشخص.
- [ ] دادهٔ کاربران در متغیر global نباشد. store را به کدی که لازمش دارد پاس بدهید.

تست‌های کلاس مستقیم <code dir="ltr">handle(conn)</code> را صدا می‌زنند، پس وقتی به <code dir="ltr">net/http</code> بروید دیگر کامپایل نمی‌شوند. آن‌ها را با <code dir="ltr">httptest</code> بازنویسی کنید و همان رفتارها را بررسی کنید.

### ۲. عملیات CRUD را بسازید

با یک store در حافظه شروع کنید. ممکن است چند درخواست هم‌زمان برسند، پس با mutex از آن محافظت کنید.

| درخواست | پاسخ موفق | توضیح |
|---|---|---|
| <code dir="ltr">POST /users</code> | 201 و کاربر | هدر <code dir="ltr">Location</code> برابر <code dir="ltr">/users/{id}</code> باشد |
| <code dir="ltr">GET /users</code> | 200 و یک آرایه | مرتب بر اساس ID. فهرست خالی <code dir="ltr">[]</code> است، نه <code dir="ltr">null</code> |
| <code dir="ltr">GET /users/{id}</code> | 200 و کاربر | |
| <code dir="ltr">PUT /users/{id}</code> | 200 و کاربر جدید | هر دو فیلد جایگزین می‌شوند. ID عوض نمی‌شود |
| <code dir="ltr">DELETE /users/{id}</code> | 204 بدون بدنه | حذف دوباره 404 می‌دهد |

بدنهٔ درخواست این شکلی است. مقدار <code dir="ltr">id</code> را سرور تعیین می‌کند.

</div>

```json
{"name": "Ada", "email": "ada@example.test"}
```

<div dir="rtl">

- فیلد <code dir="ltr">name</code>: فاصله‌های دو طرف را حذف کنید. باید ۱ تا ۸۰ کاراکتر باشد (یونیکد، نه بایت) و کاراکتر NUL نداشته باشد.
- فیلد <code dir="ltr">email</code>: حداکثر ۲۵۴ کاراکتر و مطابق الگوی فایل [openapi.json](openapi.json). باید یکتا باشد و <code dir="ltr">ADA@example.test</code> با <code dir="ltr">ada@example.test</code> یکی حساب می‌شود.
- هر دو فیلد لازم‌اند. فیلد ناشناخته را رد کنید.
- اگر <code dir="ltr">PUT</code> رد شد، کاربر ذخیره‌شده نباید تغییر کند.

هر خطا یک JSON با یک فیلد است، مثل <code dir="ltr">{"error":"user not found"}</code>. جزئیات داخلی را در لاگ سرور بنویسید، نه در پاسخ.

| مشکل | وضعیت |
|---|---|
| ID نامعتبر، JSON خراب، JSON اضافه، یا فیلد کم، ناشناخته یا نامعتبر | 400 |
| کاربر وجود ندارد | 404 |
| ایمیل قبلاً استفاده شده | 409 |
| بدنه بزرگ‌تر از 16 KiB است | 413 |
| مقدار <code dir="ltr">Content-Type</code> برابر <code dir="ltr">application/json</code> نیست | 415 |
| خطای غیرمنتظرهٔ ذخیره‌سازی | 500 |

دستی امتحان کنید:

</div>

```bash
base=http://127.0.0.1:8080
curl -i "$base/users"
curl -i -H 'Content-Type: application/json' -d '{"name":"Ada","email":"ada@example.test"}' "$base/users"
curl -i "$base/users/1"
curl -i -X PUT -H 'Content-Type: application/json' -d '{"name":"Ada L","email":"ada.l@example.test"}' "$base/users/1"
curl -i -X DELETE "$base/users/1"
```

<div dir="rtl">

### ۳. تست بنویسید

تست مهم‌ترین بخش است. اگر API کار کند ولی تست نداشته باشد، تمرین تمام نشده است.

- [ ] **اعتبارسنجی:** تست جدولی (table-driven) برای نام‌ها و ایمیل‌های درست و غلط. یک نام با آپاستروف و یک نام فارسی هم داشته باشید.
- [ ] **ذخیره‌سازی:** ساختن، خواندن، فهرست، جایگزینی، حذف، ایمیل تکراری و کاربر ناموجود را تست کنید.
- [ ] **handlerها:** هر پنج عملیات را با <code dir="ltr">httptest</code> تست کنید. وضعیت، هدرها و بدنه را بررسی کنید.
- [ ] **خطاها:** برای هر ردیف جدول خطا حداقل یک تست بنویسید. برای 500 یک store ساختگی بنویسید که همیشه خطا می‌دهد.
- [ ] **بعد از تغییر:** بعد از <code dir="ltr">PUT</code> و <code dir="ltr">DELETE</code> و یک <code dir="ltr">PUT</code> ردشده، کاربر را دوباره بخوانید.
- [ ] **درخواست‌های هم‌زمان:** از چند goroutine کاربر بسازید و تست را با <code dir="ltr">-race</code> اجرا کنید.
- [ ] **باگی که پیدا کردید:** تستی بنویسید که شکست بخورد، باگ را درست کنید و ببینید تست پاس می‌شود.

هر تست دادهٔ خودش را می‌سازد و باید به‌تنهایی و با هر ترتیبی پاس شود. قبل از هر push این‌ها را اجرا کنید:

</div>

```bash
gofmt -l .
go vet ./...
go test -count=1 ./...
go test -race ./...
go test -cover ./...
```

<div dir="rtl">

دستور <code dir="ltr">gofmt -l .</code> نباید چیزی چاپ کند. <code dir="ltr">-race</code> به یک کامپایلر C مثل <code dir="ltr">gcc</code> نیاز دارد. از عدد coverage برای پیدا کردن کدهای تست‌نشده استفاده کنید، نه به عنوان نمره.

## بخش‌های امتیازی

بعد از کامل شدن بخش‌های اجباری، این‌ها را به هر ترتیبی که خواستید انجام دهید.

### امتیازی ۱ · دیتابیس SQLite

- [ ] یک <code dir="ltr">Store</code> دوم بنویسید که کاربران را در فایل SQLite ذخیره کند. اگر اینترفیس شما خوب باشد، handlerها تغییر نمی‌کنند.
- [ ] موقع شروع برنامه جدول را بسازید، بدون پاک کردن داده‌های قبلی.
- [ ] برای همهٔ داده‌های کاربر از placeholder یعنی <code dir="ltr">?</code> استفاده کنید. هیچ‌وقت SQL را با چسباندن رشته‌ها نسازید.
- [ ] ایمیل تکراری را با محدودیت (constraint) خود دیتابیس رد کنید.
- [ ] <code dir="ltr">rows</code> را ببندید و <code dir="ltr">rows.Err()</code> را بررسی کنید.
- [ ] همان تست‌های store را روی هر دو store اجرا کنید. از فایل واقعی SQLite در <code dir="ltr">t.TempDir()</code> استفاده کنید.
- [ ] تست کنید که بعد از بستن و باز کردن دیتابیس، کاربر هنوز وجود دارد.
- [ ] فایل دیتابیس را به <code dir="ltr">.gitignore</code> اضافه کنید.

دو درایور رایج: [mattn/go-sqlite3](https://pkg.go.dev/github.com/mattn/go-sqlite3) که کامپایلر C لازم دارد، و [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite) که لازم ندارد. ببینید درایور شما به کدام نسخهٔ Go نیاز دارد.

### امتیازی ۲ · مستندات با ابزارهای Go

- [ ] برای هر پکیج و هر نام exported یک کامنت بنویسید. کامنت با خود نام شروع شود: <code dir="ltr">// Store saves users.</code>
- [ ] حداقل یک تابع <code dir="ltr">Example</code> با کامنت <code dir="ltr">// Output:</code> بنویسید تا <code dir="ltr">go test</code> آن را بررسی کند. نمونه: [<code dir="ltr">web/filelab/example_test.go</code>](../web/filelab/example_test.go).
- [ ] مستندات خود را مثل یک فرد غریبه بخوانید. چیزی نامفهوم است؟

</div>

```bash
go doc ./internal/user
go doc -all ./internal/user
go doc -http ./internal/user   # opens a browser; needs Go 1.25 or newer
```

<div dir="rtl">

### امتیازی ۳ · Swagger

- [ ] فایل [openapi.json](openapi.json) را در مسیر <code dir="ltr">GET /openapi.json</code> ارائه کنید.
- [ ] رابط Swagger UI را در مسیر <code dir="ltr">GET /docs</code> از همین برنامهٔ Go ارائه کنید. فایل‌های [swagger-ui-dist](https://www.npmjs.com/package/swagger-ui-dist) را داخل پروژه بگذارید و با <code dir="ltr">go:embed</code> اضافه کنید تا آفلاین هم کار کند.
- [ ] هر پنج عملیات را با دکمهٔ «Try it out» امتحان کنید.
- [ ] تست کنید که هر دو مسیر کار می‌کنند. اگر API شما با قرارداد فرق دارد، یکی را اصلاح کنید.

### امتیازی ۴ · گزارش: چرا این پروژه امن نیست؟

فایل <code dir="ltr">web/SECURITY.md</code> را در حدود یک یا دو صفحه بنویسید. **حداقل پنج** مشکل در پروژهٔ کامل‌شدهٔ خودتان پیدا کنید. برای هر کدام توضیح دهید:

1. مشکل **چیست** و کجای کد است؟
2. **چطور** می‌شود از آن سوءاستفاده کرد؟ اگر می‌توانید روی کامپیوتر خودتان نشان دهید، مثلاً با <code dir="ltr">curl</code>.
3. چه **آسیبی** می‌زند؟
4. **چطور** آن را درست می‌کنید؟

چند سؤال برای شروع:

- چه کسی اجازه دارد کاربر را حذف کند؟
- چه کسی می‌تواند ترافیک بین مرورگر و سرور را بخواند؟
- اگر یک کلاینت هر دقیقه یک بایت بفرستد، یا یک میلیون درخواست بفرستد، چه می‌شود؟
- آیا یک سایت دیگر می‌تواند کاری کند که مرورگر شما فرمی به این سرور بفرستد؟
- چه دادهٔ شخصی‌ای ذخیره می‌کنیم و چه کسی می‌تواند فهرستش را ببیند؟
- وقتی کسی فرم را می‌فرستد، صفحه چه چیزی را به همه نشان می‌دهد؟

دو کار خوب را هم که پروژه همین الان انجام می‌دهد نام ببرید و بگویید جلوی چه چیزی را می‌گیرند. فقط سرور خودتان را روی کامپیوتر خودتان آزمایش کنید.

## تحویل

پروژه را کامل کنید، به مخزن خودتان push کنید و لینک را برای من بفرستید. اگر مخزن خصوصی است، به من هم دسترسی بدهید.

- [ ] همهٔ بخش‌های اجباری انجام شده و همهٔ تست‌ها پاس می‌شوند.
- [ ] در <code dir="ltr">git status</code> چیزی برای commit باقی نمانده و آخرین کد شما در GitHub یا GitLab دیده می‌شود.
- [ ] تاریخچهٔ Git شامل commitهای کوچک با پیام‌های واضح است.
- [ ] رمز، توکن، فایل اجرایی یا فایل دیتابیس در Git نیست.
- [ ] فایل <code dir="ltr">web/README.md</code> روش اجرا و تست پروژه را توضیح می‌دهد و می‌گوید کدام بخش‌های امتیازی را انجام داده‌اید.
- [ ] یک یادداشت کوتاه هم دارد: یک تصمیم طراحی و دلیلش، یک باگ که تست پیدا کرد، و یک چیز که یاد گرفتید.

بررسی آخر: مخزن خود را در یک پوشهٔ جدید clone کنید و تست‌ها را آنجا اجرا کنید. اگر پاس شوند، برای من هم کار می‌کند.

تمام نشد؟ همان چیزی را که دارید push کنید و بنویسید کجا گیر کردید.

## مستنداتی که شاید لازم داشته باشید

لازم نیست همه را بخوانید. ردیف مربوط به بخشی را که رویش کار می‌کنید باز کنید. بیشتر این صفحه‌ها انگلیسی هستند.

| موضوع | بخوانید |
|---|---|
| یادگیری Go | [تور Go](https://go.dev/tour/) · [Go با مثال](https://gobyexample.com/) · [Effective Go](https://go.dev/doc/effective_go) · [کتابخانهٔ استاندارد](https://pkg.go.dev/std) |
| یادگیری Git | [کتاب Pro Git](https://git-scm.com/book/en/v2) · [شروع با GitHub](https://docs.github.com/en/get-started/start-your-journey/hello-world) · [یادگیری Git در GitLab](https://docs.gitlab.com/topics/git/) |
| پکیج‌ها | [نوشتن کد Go](https://go.dev/doc/code) · [ساختار ماژول](https://go.dev/doc/modules/layout) |
| HTTP و مسیرها | [net/http](https://pkg.go.dev/net/http) · [مسیریابی](https://go.dev/blog/routing-enhancements) · [HTTP در MDN](https://developer.mozilla.org/en-US/docs/Web/HTTP) · [کدهای وضعیت](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status) |
| JSON | [encoding/json](https://pkg.go.dev/encoding/json) · [JSON در Go](https://go.dev/blog/json) |
| خطاها | [کار با خطاها](https://go.dev/blog/go1.13-errors) |
| mutex و هم‌زمانی | [sync](https://pkg.go.dev/sync) · [Race detector](https://go.dev/doc/articles/race_detector) |
| تست | [اولین تست](https://go.dev/doc/tutorial/add-a-test) · [testing](https://pkg.go.dev/testing) · [httptest](https://pkg.go.dev/net/http/httptest) · [تست جدولی](https://go.dev/wiki/TableDrivenTests) |
| SQLite | [دیتابیس در Go](https://go.dev/doc/database/) · [database/sql](https://pkg.go.dev/database/sql) · [زبان SQL در SQLite](https://www.sqlite.org/lang.html) · [SQL injection](https://go.dev/doc/database/sql-injection) |
| مستندات Go | [کامنت‌های مستندات](https://go.dev/doc/comment) · [مثال‌های قابل تست](https://go.dev/blog/examples) |
| Swagger | [راهنمای OpenAPI](https://learn.openapis.org/) · [نصب Swagger UI](https://swagger.io/docs/open-source-tools/swagger-ui/usage/installation/) · [embed](https://pkg.go.dev/embed) |
| امنیت | [امنیت API در OWASP](https://owasp.org/API-Security/) · [OWASP Cheat Sheets](https://cheatsheetseries.owasp.org/) · [امنیت در Go](https://go.dev/doc/security/best-practices) |

اگر صفحه‌ای باز نشد، <code dir="ltr">go doc</code> برای کتابخانهٔ استاندارد آفلاین هم کار می‌کند، مثلاً <code dir="ltr">go doc net/http.ServeMux</code>.

</div>
