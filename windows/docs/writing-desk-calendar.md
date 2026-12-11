# 写作台每日文案与水彩插画

[calendar_365.json](../internal/nativeui/assets/calendar/calendar_365.json) 按月日存放 365 条记录，覆盖普通年的 `01-01` 至 `12-31`。书籍与散文、电影、剧集、动画和纪录片各 73 条。310 条「宜」与 55 条「忌」均为 3 至 5 字，同一年内各不相同。外语作品采用本套件的中文短译，中文古籍采用简体字。宜忌和画面意象为原创。

## 外置 6 种画风目录

插画采用**全部外置**方式存放于 `windows/internal/nativeui/assets/calendar/images/` 下（不通过 `//go:embed` 打入可执行文件），每个画风为一个独立子目录（例如 `00-classic-watercolor`、`01-picture-book-wash`、`02-ink-line-white`、`03-atmospheric-wash`、`04-dramatic-pigment`、`05-porcelain-pattern`，目录内按 `MM-DD.webp` 存放全年 365 张图）。

写作台运行期按优先级自动查找外置目录（`KINPAGE_CALENDAR_DIR` / 可执行文件同级 `calendar/images/` / 用户本地数据目录 / 开发源码目录），按 `MM-DD` 匹配每日文案与画风插画，点击「换一版」同步轮换 16 种版式与 6 种画风。渲染时自动去除外部白底并保留雪、月亮和纸页等主体里的白色。

## 生图

使用当日的 `image_prompt` 作为正向提示词。让洗染边缘渐隐，四周保留约 15% 至 25% 的纯白空间。画面中的纸页、信封和表盘留空，日期、宜忌、文案与署名由界面排版。四种版式共用同一张图。深色纸面上的融纸效果需要渲染时去除白底。

支持独立负向提示词的模型可粘贴以下内容。

```text
text, typography, letters, numbers, dates, calendar grids, logos, stamp, signature, watermark, frame, border, rectangular backdrop, dark background, textured outer background, 3D render, photorealistic, glossy, plastic, heavy impasto, neon colors, cluttered background
```

按 4:5 出图，生产尺寸可用 768 × 960 或 1024 × 1280。筛图时检查四角、空白道具上的伪字、边缘色晕和浅色主体的辨识度。入库时保存为 `images/MM-DD.webp`，也可使用 PNG 或 JPG。先提供精选图时，日期缺图的展示顺序由客户端定义。

### 按月导出

从仓库根目录运行以下 PowerShell 命令。将 `$calendarMonth` 改为相应月份即可导出一个 JSON 数组。

```powershell
$calendarMonth = '04'
$calendarFile = 'windows/internal/nativeui/assets/calendar/calendar_365.json'
$calendarEntries = Get-Content -LiteralPath $calendarFile -Raw -Encoding UTF8 | ConvertFrom-Json
$calendarBatch = @($calendarEntries | Where-Object { $_.date.StartsWith("$calendarMonth-") })
$calendarOutput = Join-Path (Get-Location) "calendar-$calendarMonth.json"
[IO.File]::WriteAllText($calendarOutput, (ConvertTo-Json -InputObject $calendarBatch -Depth 4), [Text.UTF8Encoding]::new($false))
```

### 月度色盘

| 月份 | 意象 | 固定色盘 |
| --- | --- | --- |
| 01 | 深冬与新页 | misty winter blue, warm amber lamplight, snow white, muted crimson |
| 02 | 早梅与融雪 | soft plum pink, pale slate blue, warm cream, charcoal ink |
| 03 | 新芽与春风 | tender sprout green, cherry blossom pink, sky wash, sunlit ochre |
| 04 | 春雨与苔石 | celadon green, soft rain blue, warm apricot, pale lavender |
| 05 | 初夏与家常 | warm terracotta, lemon yellow, grass green, coral pink |
| 06 | 繁荫与乘凉 | lush leaf green, sea-salt blue, butter yellow, soft peach |
| 07 | 海岸与盛夏 | cerulean blue, sunlit turquoise, bright coral, crisp white |
| 08 | 晚风与微光 | twilight periwinkle, peach sunset, warm sand, muted olive |
| 09 | 桂香与记忆 | cadmium yellow, muted olive gray, warm honey, ink wash |
| 10 | 深秋与闲读 | warm ochre, cafe latte tan, dusty rose, burnt sienna |
| 11 | 初寒与室内暖光 | indigo twilight, warm cinnamon, muted slate, soft moonlight |
| 12 | 雪夜与年末 | cobalt night blue, pine green, warm tangerine, silver moon |

## 出处索引

按日期定位对应原文。剧集和纪录片优先列分集信息。关键词可用于页内查找，PBS 视频页需展开 Transcript。

### 1 月

| 日期 | 类别 | 作品与位置 | 定位词 | 来源 |
| --- | --- | --- | --- | --- |
| 01-01 | 书籍与散文 | 《绿山墙的安妮》 | `with no mistakes` | [作品原文](<https://www.gutenberg.org/cache/epub/45/pg45-images.html>) |
| 01-02 | 电影 | 《死亡诗社》 | `sometimes the most beautiful poetry` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=dead-poets-society>) |
| 01-03 | 剧集 | 《万物生灵》 · S01E07 · The Night Before Christmas | `anyone even though i'm very` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=all-creatures-great-and-small-2020&episode=s01e07>) |
| 01-04 | 动画 | 《心灵奇旅》 | `going to live every minute` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=soul>) |
| 01-05 | 纪录片 | 《自然》 · Christmas in the Alps | `beneath the snow it's always` | [PBS 官方字幕](<https://www.pbs.org/video/christmas-in-the-alps-gugtak/>) |
| 01-06 | 书籍与散文 | 《圣诞颂歌》 | `will honour christmas` | [作品原文](<https://www.gutenberg.org/cache/epub/46/pg46-images.html>) |
| 01-07 | 电影 | 《生活多美好》 | `each man's life touches` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=its-a-wonderful-life>) |
| 01-08 | 剧集 | 《我们这一天》 · S04E14 · The Cabin | `bigger house out here for` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=this-is-us-2016&episode=s04e14>) |
| 01-09 | 动画 | 《恐龙当家》 | `sometimes you got to get` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=the-good-dinosaur>) |
| 01-10 | 纪录片 | 《冰冻星球》 · S01E05 · Winter | `water around it freezes instantly` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=frozen-planet-2011&episode=s01e05>) |
| 01-11 | 书籍与散文 | 《瓦尔登湖》 | `affect the quality` | [作品原文](<https://www.gutenberg.org/cache/epub/205/pg205-images.html>) |
| 01-12 | 电影 | 《心灵访客》 | `write your first draft with` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=finding-forrester>) |
| 01-13 | 剧集 | 《心跳漏一拍》 · S03E08 · Apart | `i've realized that even though` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=heartstopper-2022&episode=s03e08>) |
| 01-14 | 动画 | 《飞屋环游记》 · 剧本印刷页 79 · 艾莉相册中的手写留言 | `thanks for the adventure` | [电影剧本](<https://assets.scriptslug.com/live/pdf/scripts/up-2009.pdf#page=80>) |
| 01-15 | 纪录片 | 《冰冻星球Ⅱ》 · S01E01 · Frozen Worlds | `at home in the water` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=frozen-planet-ii-2022&episode=s01e01>) |
| 01-16 | 书籍与散文 | 《柳林风声》 | `believe me my` | [作品原文](<https://www.gutenberg.org/cache/epub/289/pg289-images.html>) |
| 01-17 | 电影 | 《心灵捕手》 | `up to the good stuff` | [电影剧本](<https://imsdb.com/scripts/Good-Will-Hunting.html>) |
| 01-18 | 剧集 | 《诊疗中》 · S03E02 · Happiness Mission | `maybe good things will happen` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=shrinking-2023&episode=s03e02>) |
| 01-19 | 动画 | 《魔弦传说》 | `all we ever wished` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=kubo-and-the-two-strings>) |
| 01-20 | 纪录片 | 《冰冻星球》 · S01E06 · The Last Frontier | `greenhouse where fresh vegetables grow` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=frozen-planet-2011&episode=s01e06>) |
| 01-21 | 书籍与散文 | 《小妇人》 | `afraid of storms` | [作品原文](<https://www.gutenberg.org/cache/epub/514/pg514-images.html>) |
| 01-22 | 电影 | 《美丽心灵》 | `mathematics is very specific` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=a-beautiful-mind>) |
| 01-23 | 剧集 | 《吉尔莫女孩》 · S02E08 · The Ins and Outs of Inns | `work i got an inspiration` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=gilmore-girls&episode=s02e08>) |
| 01-24 | 动画 | 《冰雪奇缘2》 | `our first trip like this` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=frozen-ii>) |
| 01-25 | 纪录片 | 《晚安机遇号》 | `whole project was bound together` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=good-night-oppy>) |
| 01-26 | 书籍与散文 | 《简·爱》 | `i am no bird` | [作品原文](<https://www.gutenberg.org/cache/epub/1260/pg1260-images.html>) |
| 01-27 | 电影 | 《留校联盟》 | `confront our challenges with heads` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=the-holdovers>) |
| 01-28 | 剧集 | 《我们这一天》 · S02E12 · Clooney | `pot of boiling water just` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=this-is-us-2016&episode=s02e12>) |
| 01-29 | 动画 | 《钢铁巨人》 | `you are who you choose` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=the-iron-giant>) |
| 01-30 | 纪录片 | 《地球脉动》 · S01E06 · Ice Worlds | `every winter emperor penguins leave` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=planet-earth-2006&episode=s01e06>) |
| 01-31 | 书籍与散文 | 《秘密花园》 | `moor was blue` | [作品原文](<https://www.gutenberg.org/cache/epub/113/pg113-images.html>) |

### 2 月

| 日期 | 类别 | 作品与位置 | 定位词 | 来源 |
| --- | --- | --- | --- | --- |
| 02-01 | 电影 | 《土拨鼠之日》 | `no matter what happens tomorrow` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=groundhog-day>) |
| 02-02 | 剧集 | 《小小安妮》 · S02E03 · The True Seeing is Within | `believe there's always a bit` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=anne-2017&episode=s02e03>) |
| 02-03 | 动画 | 《花木兰》 | `flower that blooms in adversity` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=mulan>) |
| 02-04 | 纪录片 | 《地球的夜晚》 · S01E02 · Frozen Nights | `darkness gives way to light` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=night-on-earth-2020&episode=s01e02>) |
| 02-05 | 书籍与散文 | 《绿山墙的安妮》 | `kindred spirits are` | [作品原文](<https://www.gutenberg.org/cache/epub/45/pg45-images.html>) |
| 02-06 | 电影 | 《电子情书》 | `bouquet of newly sharpened pencils` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=youve-got-mail>) |
| 02-07 | 剧集 | 《化学课》 · S01E07 · Book of Calvin | `this earth is love generously` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=lessons-in-chemistry-2023&episode=s01e07>) |
| 02-08 | 动画 | 《魔女宅急便》 | `friend with whom to laugh` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=kikis-delivery-service>) |
| 02-09 | 纪录片 | 《冰冻星球》 · S01E01 · To The Ends Of The Earth | `our journey with sufficient warmth` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=frozen-planet-2011&episode=s01e01>) |
| 02-10 | 书籍与散文 | 《吉檀迦利》 | `the same stream of life` | [作品原文](<https://www.gutenberg.org/cache/epub/7164/pg7164-images.html>) |
| 02-11 | 电影 | 《当哈利遇到莎莉》 | `realize you want to spend` | [台词摘录](<https://en.wikiquote.org/wiki/When_Harry_Met_Sally...>) |
| 02-12 | 剧集 | 《心跳漏一拍》 · S01E03 · Episode 3 | `always put our friendship first` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=heartstopper-2022&episode=s01e03>) |
| 02-13 | 动画 | 《怪诞小镇》 · S01E07 · Double Dipper | `many friends as pacifica but` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=gravity-falls-2012&episode=s01e07>) |
| 02-14 | 纪录片 | 《冰冻星球Ⅱ》 · S01E04 · Frozen South | `a gentle nudge from mother` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=frozen-planet-ii-2022&episode=s01e04>) |
| 02-15 | 书籍与散文 | 《尖枞树之乡》 | `village was but half awake` | [作品原文](<https://www.gutenberg.org/files/367/367-h/367-h.htm>) |
| 02-16 | 电影 | 《公主新娘》 | `it can do is delay` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=princess-bride-the>) |
| 02-17 | 剧集 | 《某人某地》 · S02E01 · NNP | `know there are mixed emotions` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=somebody-somewhere-2022&episode=s02e01>) |
| 02-18 | 动画 | 《青春变形记》 | `imagine the people i love` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=turning-red>) |
| 02-19 | 纪录片 | 《七个世界，一个星球》 · S01E06 · North America | `snow and ice are starting` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=seven-worlds-one-planet-2019&episode=s01e06>) |
| 02-20 | 书籍与散文 | 《柳林风声》 | `spring was moving` | [作品原文](<https://www.gutenberg.org/cache/epub/289/pg289-images.html>) |
| 02-21 | 电影 | 《卡萨布兰卡》 | `we'll always have paris` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=casablanca>) |
| 02-22 | 剧集 | 《小学风云》 · S02E06 · Candy Zombies | `avoiding making new friends because` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=abbott-elementary-2021&episode=s02e06>) |
| 02-23 | 动画 | 《玛丽和马克思》 | `a magic beauty cream` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=mary-and-max>) |
| 02-24 | 纪录片 | 《主厨的餐桌》 · S01E06 · Magnus Nilsson | `all these local ingredients` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=chefs-table-2015&episode=s01e06>) |
| 02-25 | 书籍与散文 | 《爱玛》 | `no charm equal to tenderness` | [作品原文](<https://www.gutenberg.org/cache/epub/158/pg158-images.html>) |
| 02-26 | 电影 | 《迷离世界》 | `i wrestled with reality` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=harvey>) |
| 02-27 | 剧集 | 《善地》 · S03E12 · Pandemonium | `look forward to putting the` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=the-good-place-2016&episode=s03e12>) |
| 02-28 | 动画 | 《希尔达》 · S01E03 · Chapter 3: The Bird Parade | `make friends with all manner` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=hilda-2018&episode=s01e03>) |

### 3 月

| 日期 | 类别 | 作品与位置 | 定位词 | 来源 |
| --- | --- | --- | --- | --- |
| 03-01 | 纪录片 | 《绿色星球》 · S01E03 · Seasonal Worlds | `first warm days of spring` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=the-green-planet-2022&episode=s01e03>) |
| 03-02 | 书籍与散文 | 《新月集·金香花》 | `became a champa flower just` | [作品原文](<https://www.gutenberg.org/cache/epub/6520/pg6520-images.html>) |
| 03-03 | 电影 | 《降临》 | `using two hands` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=arrival>) |
| 03-04 | 剧集 | 《尝试》 · S04E02 · Ghosting | `garden you need to take` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=trying-2020&episode=s04e02>) |
| 03-05 | 动画 | 《虫虫危机》 | `little bit of sunshine and` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=a-bugs-life>) |
| 03-06 | 纪录片 | 《地球脉动Ⅱ》 · S01E05 · Grasslands | `grasses have the extraordinary ability` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=planet-earth-ii-2016&episode=s01e05>) |
| 03-07 | 书籍与散文 | 《秘密花园》 | `where you tend` | [作品原文](<https://www.gutenberg.org/cache/epub/113/pg113-images.html>) |
| 03-08 | 电影 | 《洛奇》 | `without such good people around` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=rocky>) |
| 03-09 | 剧集 | 《小小安妮》 · S01E03 · But What Is So Headstrong as Youth | `most beautiful place on earth` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=anne-2017&episode=s01e03>) |
| 03-10 | 动画 | 《功夫熊猫》 | `matter what you do that` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=kung-fu-panda>) |
| 03-11 | 纪录片 | 《色彩之旅》 · S01E02 · Hiding in Colour | `travel busily from flower to` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=life-in-colour-2021&episode=s01e02>) |
| 03-12 | 书籍与散文 | 《汤姆·索亚历险记》 | `not such a hollow world` | [作品原文](<https://www.gutenberg.org/cache/epub/74/pg74-images.html>) |
| 03-13 | 电影 | 《回到未来》 | `realize the vision of that` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=back-to-the-future>) |
| 03-14 | 剧集 | 《足球教练》 · S03E02 · (I Don't Want to Go to) Chelsea | `trent's writing a book about` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=ted-lasso-2020&episode=s03e02>) |
| 03-15 | 动画 | 《拜见罗宾逊一家》 | `it takes is some imagination` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=meet-the-robinsons>) |
| 03-16 | 纪录片 | 《绿色星球》 · S01E05 · Human Worlds | `pollen from a different almond` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=the-green-planet-2022&episode=s01e05>) |
| 03-17 | 书籍与散文 | 《傲慢与偏见》 | `enjoyment like reading` | [作品原文](<https://www.gutenberg.org/cache/epub/1342/pg1342-images.html>) |
| 03-18 | 电影 | 《十月的天空》 | `can't even begin to tell` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=october-sky>) |
| 03-19 | 剧集 | 《万物生灵》 · S04E04 · By the Book | `although it's tempting to want` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=all-creatures-great-and-small-2020&episode=s04e04>) |
| 03-20 | 动画 | 《疯狂动物城》 | `becoming a carrot farmer` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=zootopia>) |
| 03-21 | 纪录片 | 《地球脉动》 · S01E03 · Fresh Water | `moisture rising as water vapor` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=planet-earth-2006&episode=s01e03>) |
| 03-22 | 书籍与散文 | 《草叶集》 | `afoot and light hearted` | [作品原文](<https://www.gutenberg.org/files/1322/1322-h/1322-h.htm>) |
| 03-23 | 电影 | 《火星救援》 | `you solve one problem` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=the-martian>) |
| 03-24 | 剧集 | 《小小安妮》 · S03E01 · A Secret Which I Desired to Divine | `questions learn about you your` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=anne-2017&episode=s03e01>) |
| 03-25 | 动画 | 《侧耳倾听》 | `i don't know about writing` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=whisper-of-the-heart>) |
| 03-26 | 纪录片 | 《完美星球》 · S01E05 · Humans | `their roots penetrate the ground` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=a-perfect-planet-2021&episode=s01e05>) |
| 03-27 | 书籍与散文 | 《兰亭集序》 | `惠风和畅` | [古籍原文](<https://zh.wikisource.org/zh-hans/%E8%98%AD%E4%BA%AD%E9%9B%86%E5%BA%8F>) |
| 03-28 | 电影 | 《侏罗纪公园》 | `life breaks free` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=jurassic-park>) |
| 03-29 | 剧集 | 《尝试》 · S02E07 · Lift Me Up | `remember everyone to follow your` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=trying-2020&episode=s02e07>) |
| 03-30 | 动画 | 《降世神通：最后的气宗》 · S01E07 · The Spirit World (Winter Solstice, Part 1) | `hope that the forest would` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=avatar-the-last-airbender&episode=s01e07>) |
| 03-31 | 纪录片 | 《自然》 · How Do Baby Bald Eagles Learn To Fly? | `we all plant more trees` | [PBS 官方字幕](<https://www.pbs.org/video/how-do-baby-bald-eagles-learn-to-fly-wild-critters-usa-xr0etv/>) |

### 4 月

| 日期 | 类别 | 作品与位置 | 定位词 | 来源 |
| --- | --- | --- | --- | --- |
| 04-01 | 书籍与散文 | 《瓦尔登湖》 | `heaven is under` | [作品原文](<https://www.gutenberg.org/cache/epub/205/pg205-images.html>) |
| 04-02 | 电影 | 《米其林情缘》 | `the heavy rain last night` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=the-hundred-foot-journey>) |
| 04-03 | 剧集 | 《德雷尔一家》 · S02E04 · Season 2, Episode 4 | `let's just enjoy being together` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=the-durrells-2016&episode=s02e04>) |
| 04-04 | 动画 | 《布鲁伊》 · S01E43 · Camping | `big tree with fruit on` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=bluey-2018&episode=s01e43>) |
| 04-05 | 纪录片 | 《美国大师》 · Maryam Taghavi: Estranged Letters | `between one color and another` | [PBS 官方字幕](<https://www.pbs.org/video/maryam-taghavi-estranged-letters-5bxigy/>) |
| 04-06 | 书籍与散文 | 《秘密花园》 | `newly turned earth` | [作品原文](<https://www.gutenberg.org/cache/epub/113/pg113-images.html>) |
| 04-07 | 电影 | 《帕特森》 | `important to learn new things` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=paterson>) |
| 04-08 | 剧集 | 《小学风云》 · S03E12 · Mother's Day | `amount of pressure on ourselves` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=abbott-elementary-2021&episode=s03e12>) |
| 04-09 | 动画 | 《头脑特工队》 | `it can be tough moving` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=inside-out>) |
| 04-10 | 纪录片 | 《光影与魔法》 · S02E02 · There Must Be a Better Way | `the droplets stick together` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=light-magic-2022&episode=s02e02>) |
| 04-11 | 书籍与散文 | 《飞鸟集》 | `the world puts` | [作品原文](<https://www.gutenberg.org/cache/epub/6524/pg6524-images.html>) |
| 04-12 | 电影 | 《伯德小姐》 | `maybe they are the same` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=lady-bird>) |
| 04-13 | 剧集 | 《我们这一天》 · S05E15 · Jerry 2.0 | `today for the first time` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=this-is-us-2016&episode=s05e15>) |
| 04-14 | 动画 | 《回忆中的玛妮》 | `doesn't change our love for` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=when-marnie-was-there>) |
| 04-15 | 纪录片 | 《自然》 · An Apple Snail A Day... Saves This Bird of Prey | `feeling pretty lucky and grateful` | [PBS 官方字幕](<https://www.pbs.org/video/an-apple-snail-a-day-saves-this-bird-of-prey-xasttf/>) |
| 04-16 | 书籍与散文 | 《庄子·逍遥游》 | `覆杯水于坳堂之上` | [古籍原文](<https://zh.wikisource.org/zh-hans/%E8%8E%8A%E5%AD%90/%E9%80%8D%E9%81%99%E9%81%8A>) |
| 04-17 | 电影 | 《朱诺》 | `i never realize how much` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=juno>) |
| 04-18 | 剧集 | 《某人某地》 · S01E05 · Tee-Tee Pa-Pah | `could foster for a couple` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=somebody-somewhere-2022&episode=s01e05>) |
| 04-19 | 动画 | 《凯尔经的秘密》 | `illuminators do not have to` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=secret-of-kells-the>) |
| 04-20 | 纪录片 | 《完美星球》 · S01E03 · Weather | `rain clouds form` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=a-perfect-planet-2021&episode=s01e03>) |
| 04-21 | 书籍与散文 | 《小公主》 | `can be a princess inside` | [作品原文](<https://www.gutenberg.org/cache/epub/146/pg146-images.html>) |
| 04-22 | 电影 | 《帕丁顿熊2》 | `the bottom of the ladder` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=paddington-2>) |
| 04-23 | 剧集 | 《寻宝搭档》 · S03E01 · Series 3, Episode 1 | `and those cracks become moist` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=detectorists-2014&episode=s03e01>) |
| 04-24 | 动画 | 《希尔达》 · S01E07 · Chapter 7: The Lost Clan | `good urban flora for years` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=hilda-2018&episode=s01e07>) |
| 04-25 | 纪录片 | 《最大的小小农场》 | `sequester over a hundred million` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=the-biggest-little-farm>) |
| 04-26 | 书籍与散文 | 《超然台记》 | `凡物皆有可观` | [古籍原文](<https://zh.wikisource.org/zh-hans/%E8%B6%85%E7%84%B6%E8%87%BA%E8%A8%98>) |
| 04-27 | 电影 | 《理智与情感》 | `alone that i was risking` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=sense-and-sensibility>) |
| 04-28 | 剧集 | 《化学课》 · S01E08 · Introduction to Chemistry | `being heard we would love` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=lessons-in-chemistry-2023&episode=s01e08>) |
| 04-29 | 动画 | 《怪诞小镇》 · S02E07 · Society of the Blind Eye | `begin to put myself together` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=gravity-falls-2012&episode=s02e07>) |
| 04-30 | 纪录片 | 《地球脉动》 · S01E08 · Jungles | `fungi are connected to tree` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=planet-earth-2006&episode=s01e08>) |

### 5 月

| 日期 | 类别 | 作品与位置 | 定位词 | 来源 |
| --- | --- | --- | --- | --- |
| 05-01 | 书籍与散文 | 《爱默生随笔第二集》 | `making the commonest offices beautiful` | [作品原文](<https://www.gutenberg.org/cache/epub/2945/pg2945-images.html>) |
| 05-02 | 电影 | 《落魄大厨》 | `reminded me why i write` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=chef>) |
| 05-03 | 剧集 | 《化学课》 · S01E04 · Primitive Instinct | `learn where you came from` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=lessons-in-chemistry-2023&episode=s01e04>) |
| 05-04 | 动画 | 《料理鼠王》 | `like music you can taste` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=ratatouille>) |
| 05-05 | 纪录片 | 《主厨的餐桌》 · S01E03 · Francis Mallmann | `possibility to work in fresh` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=chefs-table-2015&episode=s01e03>) |
| 05-06 | 书籍与散文 | 《秘密花园》 | `was shining and` | [作品原文](<https://www.gutenberg.org/cache/epub/113/pg113-images.html>) |
| 05-07 | 电影 | 《朱莉与朱莉娅》 | `the first edition of the` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=julie-and-julia>) |
| 05-08 | 剧集 | 《万物生灵》 · S01E01 · You've Got to Dream | `news jaspar's mange has cleared` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=all-creatures-great-and-small-2020&episode=s01e01>) |
| 05-09 | 动画 | 《超能陆战队》 | `this beautiful new campus` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=big-hero-6>) |
| 05-10 | 纪录片 | 《街头绝味：亚洲》 · S01E02 · Osaka, Japan | `people would place griddles` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=street-food-2019&episode=s01e02>) |
| 05-11 | 书籍与散文 | 《柳林风声》 | `been working very` | [作品原文](<https://www.gutenberg.org/cache/epub/289/pg289-images.html>) |
| 05-12 | 电影 | 《阳光小美女》 | `a real loser is somebody` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=little-miss-sunshine>) |
| 05-13 | 剧集 | 《心跳漏一拍》 · S03E06 · Body | `social media um just wanting` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=heartstopper-2022&episode=s03e06>) |
| 05-14 | 动画 | 《亚特兰蒂斯：失落的帝国》 | `whole chain of flower shops` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=atlantis-the-lost-empire>) |
| 05-15 | 纪录片 | 《主厨的餐桌》 · S01E04 · Niki Nakayama | `didn't think such a small` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=chefs-table-2015&episode=s01e04>) |
| 05-16 | 书籍与散文 | 《傲慢与偏见》 | `rocks and mountains` | [作品原文](<https://www.gutenberg.org/cache/epub/1342/pg1342-images.html>) |
| 05-17 | 电影 | 《实习生》 | `musicians don't retire` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=the-intern>) |
| 05-18 | 剧集 | 《尝试》 · S03E03 · Capture the Flag | `mummy and sister flower who` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=trying-2020&episode=s03e03>) |
| 05-19 | 动画 | 《疯狂原始人》 | `calling it a hug` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=the-croods>) |
| 05-20 | 纪录片 | 《绿色星球》 · S01E01 · Tropical Worlds | `flourishing sky gardens` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=the-green-planet-2022&episode=s01e01>) |
| 05-21 | 书籍与散文 | 《绿野仙踪》 | `matter how dreary and gray` | [作品原文](<https://www.gutenberg.org/cache/epub/55/pg55-images.html>) |
| 05-22 | 电影 | 《哈里斯夫人闯巴黎》 | `their wish is to complete` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=mrs-harris-goes-to-paris>) |
| 05-23 | 剧集 | 《小学风云》 · S04E06 · The Deli | `good time with the little` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=abbott-elementary-2021&episode=s04e06>) |
| 05-24 | 动画 | 《公主与青蛙》 | `last night together as frogs` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=the-princess-and-the-frog>) |
| 05-25 | 纪录片 | 《街头绝味：亚洲》 · S01E08 · Singapore | `it is worth keeping` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=street-food-2019&episode=s01e08>) |
| 05-26 | 书籍与散文 | 《蓝色城堡》 | `almost all the evil in` | [作品原文](<https://www.gutenberg.org/cache/epub/67979/pg67979-images.html>) |
| 05-27 | 电影 | 《小猪宝贝》 | `animals that don't seem to` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=babe>) |
| 05-28 | 剧集 | 《某人某地》 · S01E06 · Life Could Be a Dream | `your yields will increase over` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=somebody-somewhere-2022&episode=s01e06>) |
| 05-29 | 动画 | 《疯狂原始人2》 | `perfect place to call home` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=the-croods-a-new-age>) |
| 05-30 | 纪录片 | 《美国大师》 · Warren King: King of Cardboard | `opened up a whole new` | [PBS 官方字幕](<https://www.pbs.org/video/warren-king-king-of-cardboard-kksmwm/>) |
| 05-31 | 书籍与散文 | 《归去来兮辞》 | `风飘飘而吹衣` | [古籍原文](<https://zh.wikisource.org/zh-hans/%E6%AD%B8%E5%8E%BB%E4%BE%86%E8%BE%AD%E4%B8%A6%E5%BA%8F>) |

### 6 月

| 日期 | 类别 | 作品与位置 | 定位词 | 来源 |
| --- | --- | --- | --- | --- |
| 06-01 | 电影 | 《爱在黎明破晓前》 | `there's any kind of god` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=before-sunrise>) |
| 06-02 | 剧集 | 《德雷尔一家》 · S02E02 · Season 2, Episode 2 | `firefly beautiful in itself and` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=the-durrells-2016&episode=s02e02>) |
| 06-03 | 动画 | 《海底总动员》 | `can't never let anything happen` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=finding-nemo>) |
| 06-04 | 纪录片 | 《完美星球》 · S01E02 · The Sun | `most of the summer's abundance` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=a-perfect-planet-2021&episode=s01e02>) |
| 06-05 | 书籍与散文 | 《瓦尔登湖》 | `had three chairs` | [作品原文](<https://www.gutenberg.org/cache/epub/205/pg205-images.html>) |
| 06-06 | 电影 | 《隐藏人物》 | `set sail on this new` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=hidden-figures>) |
| 06-07 | 剧集 | 《万物生灵》 · S05E06 · Glass Half Full | `shining the birds are singing` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=all-creatures-great-and-small-2020&episode=s05e06>) |
| 06-08 | 动画 | 《怪兽大学》 | `welcome you to your new` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=monsters-university>) |
| 06-09 | 纪录片 | 《小小世界》 · S01E02 · Jungle | `every tree is home to` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=tiny-world-2020&episode=s01e02>) |
| 06-10 | 书籍与散文 | 《草叶集》 | `observing a spear of summer` | [作品原文](<https://www.gutenberg.org/files/1322/1322-h/1322-h.htm>) |
| 06-11 | 电影 | 《白日梦想家》 | `if i like a moment` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=the-secret-life-of-walter-mitty>) |
| 06-12 | 剧集 | 《善地》 · S03E08 · Don't Let the Good Life Pass You By | `have the smallest carbon footprint` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=the-good-place-2016&episode=s03e08>) |
| 06-13 | 动画 | 《功夫熊猫3》 | `you only do what you` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=kung-fu-panda-3>) |
| 06-14 | 纪录片 | 《全球绝美国家公园》 · S01E04 · Monterey Bay National Marine Sanctuary, USA | `cold water welling up from` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=our-great-national-parks-2022&episode=s01e04>) |
| 06-15 | 书籍与散文 | 《海底两万里》 | `the sea is everything` | [作品原文](<https://www.gutenberg.org/cache/epub/164/pg164-images.html>) |
| 06-16 | 电影 | 《再次出发之纽约遇见你》 | `these beautiful effervescent pearls` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=begin-again>) |
| 06-17 | 剧集 | 《小学风云》 · S04E15 · 100th Day of School | `me with that moving forward` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=abbott-elementary-2021&episode=s04e15>) |
| 06-18 | 动画 | 《希尔达》 · S02E06 · Chapter 6: The Old Bells of Trolberg | `and count as many woffs` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=hilda-2018&episode=s02e06>) |
| 06-19 | 纪录片 | 《小小世界》 · S01E06 · Garden | `the garden comes alive` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=tiny-world-2020&episode=s01e06>) |
| 06-20 | 书籍与散文 | 《秘密花园》 | `new reposeful sleep` | [作品原文](<https://www.gutenberg.org/cache/epub/113/pg113-images.html>) |
| 06-21 | 电影 | 《午餐盒》 | `sometimes the wrong train` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=the-lunchbox>) |
| 06-22 | 剧集 | 《我们这一天》 · S06E08 · The Guitar Man | `was thinking maybe you and` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=this-is-us-2016&episode=s06e08>) |
| 06-23 | 动画 | 《无敌破坏王》 | `you're gonna be a racer` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=wreck-it-ralph>) |
| 06-24 | 纪录片 | 《珍》 | `teeming life of the vibrant` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=jane>) |
| 06-25 | 书籍与散文 | 《瓦尔登湖》 | `rather sit on` | [作品原文](<https://www.gutenberg.org/cache/epub/205/pg205-images.html>) |
| 06-26 | 电影 | 《花生酱猎鹰》 | `if you believe in yourself` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=the-peanut-butter-falcon>) |
| 06-27 | 剧集 | 《德雷尔一家》 · S02E06 · Season 2, Episode 6 | `mensara mensis mensis i'd love` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=the-durrells-2016&episode=s02e06>) |
| 06-28 | 动画 | 《魔法满屋》 | `our new home a paradise` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=encanto>) |
| 06-29 | 纪录片 | 《七个世界，一个星球》 · S01E07 · Africa | `share this knowledge with youngsters` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=seven-worlds-one-planet-2019&episode=s01e07>) |
| 06-30 | 书籍与散文 | 《飞鸟集》 | `of the butterfly` | [作品原文](<https://www.gutenberg.org/cache/epub/6524/pg6524-images.html>) |

### 7 月

| 日期 | 类别 | 作品与位置 | 定位词 | 来源 |
| --- | --- | --- | --- | --- |
| 07-01 | 电影 | 《爱在日落黄昏时》 | `of such beautiful specific details` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=before-sunset>) |
| 07-02 | 剧集 | 《德雷尔一家》 · S03E03 · Season 3, Episode 3 | `kick off your shoes and` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=the-durrells-2016&episode=s03e03>) |
| 07-03 | 动画 | 《海洋奇缘》 | `idea why the ocean chose` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=moana>) |
| 07-04 | 纪录片 | 《蓝色星球Ⅱ》 · S01E01 · One Ocean | `you just need the patience` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=blue-planet-ii-2017&episode=s01e01>) |
| 07-05 | 书籍与散文 | 《海底两万里》 | `nothing but love and emotion` | [作品原文](<https://www.gutenberg.org/cache/epub/164/pg164-images.html>) |
| 07-06 | 电影 | 《少年派的奇幻漂流》 | `we're going to live together` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=life-of-pi>) |
| 07-07 | 剧集 | 《心跳漏一拍》 · S02E08 · Perfect | `know you like everything to` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=heartstopper-2022&episode=s02e08>) |
| 07-08 | 动画 | 《夏日友晴天》 | `write to us every single` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=luca>) |
| 07-09 | 纪录片 | 《史前星球》 · S01E03 · Freshwater | `the two waters flow side` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=prehistoric-planet-2022&episode=s01e03>) |
| 07-10 | 书籍与散文 | 《前赤壁赋》 | `耳得之而为声` | [古籍原文](<https://zh.wikisource.org/zh-hans/%E5%89%8D%E8%B5%A4%E5%A3%81%E8%B3%A6>) |
| 07-11 | 电影 | 《海上钢琴师》 | `could listen to the music` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=the-legend-of-1900>) |
| 07-12 | 剧集 | 《善地》 · S04E09 · The Answer | `work building a relationship like` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=the-good-place-2016&episode=s04e09>) |
| 07-13 | 动画 | 《海洋之歌》 | `all the fairies home across` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=song-of-the-sea>) |
| 07-14 | 纪录片 | 《蓝色星球Ⅱ》 · S01E03 · Coral Reefs | `extract calcium carbonate from the` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=blue-planet-ii-2017&episode=s01e03>) |
| 07-15 | 书籍与散文 | 《哈克贝利·费恩历险记》 | `there warn't no home like` | [作品原文](<https://www.gutenberg.org/cache/epub/76/pg76-images.html>) |
| 07-16 | 电影 | 《少年时代》 | `the moment seizes us` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=boyhood>) |
| 07-17 | 剧集 | 《德雷尔一家》 · S01E01 · Episode 1 | `a journey always moving forward` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=the-durrells-2016&episode=s01e01>) |
| 07-18 | 动画 | 《鬼妈妈》 | `of stars in the middle` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=coraline>) |
| 07-19 | 纪录片 | 《色彩之旅》 · S01E01 · Seeing in Colour | `is the first to disappear` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=life-in-colour-2021&episode=s01e01>) |
| 07-20 | 书籍与散文 | 《八十天环游地球》 | `course was to wait patiently` | [作品原文](<https://www.gutenberg.org/cache/epub/103/pg103-images.html>) |
| 07-21 | 电影 | 《阿甘正传》 | `could remember my first pair` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=forrest-gump>) |
| 07-22 | 剧集 | 《德雷尔一家》 · S04E06 · Season 4, Episode 6 | `you're after a little light` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=the-durrells-2016&episode=s04e06>) |
| 07-23 | 动画 | 《崖上的波妞》 | `when this well is full` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=ponyo>) |
| 07-24 | 纪录片 | 《蓝色星球Ⅱ》 · S01E05 · Green Seas | `the sea's only flowering plants` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=blue-planet-ii-2017&episode=s01e05>) |
| 07-25 | 书籍与散文 | 《飞鸟集》 | `light that glows` | [作品原文](<https://www.gutenberg.org/cache/epub/6524/pg6524-images.html>) |
| 07-26 | 电影 | 《鲸骑士》 | `even if you're the leader` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=whale-rider>) |
| 07-27 | 剧集 | 《某人某地》 · S01E03 · Egg Shells | `gonna stay behind though because` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=somebody-somewhere-2022&episode=s01e03>) |
| 07-28 | 动画 | 《驯龙高手3》 | `crawl back into the sea` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=how-to-train-your-dragon-the-hidden-world>) |
| 07-29 | 纪录片 | 《我的章鱼老师》 | `almost on a weekly basis` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=my-octopus-teacher>) |
| 07-30 | 书籍与散文 | 《柳林风声》 | `intoxicated with the` | [作品原文](<https://www.gutenberg.org/cache/epub/289/pg289-images.html>) |
| 07-31 | 电影 | 《世上最快的印第安摩托》 | `as well be a vegetable` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=worlds-fastest-indian-the>) |

### 8 月

| 日期 | 类别 | 作品与位置 | 定位词 | 来源 |
| --- | --- | --- | --- | --- |
| 08-01 | 剧集 | 《某人某地》 · S03E03 · Porch Lyfe | `yourself like silently or quietly` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=somebody-somewhere-2022&episode=s03e03>) |
| 08-02 | 动画 | 《宇宙小子》 · S01E01 · Gem Glow | `ahh sunset my favorite time` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=steven-universe-2013&episode=s01e01>) |
| 08-03 | 纪录片 | 《地球的夜晚》 · S01E06 · Dusk Till Dawn | `light fades new worlds awake` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=night-on-earth-2020&episode=s01e06>) |
| 08-04 | 书籍与散文 | 《安妮的梦想小屋》 | `wonder what it would be` | [作品原文](<https://www.gutenberg.org/cache/epub/51/pg51-images.html>) |
| 08-05 | 电影 | 《爱在午夜降临前》 | `this is real life` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=before-midnight>) |
| 08-06 | 剧集 | 《心跳漏一拍》 · S03E04 · Journey | `it was a good decision` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=heartstopper-2022&episode=s03e04>) |
| 08-07 | 动画 | 《小马王》 | `my heart torn two ways` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=spirit-stallion-of-the-cimarron>) |
| 08-08 | 纪录片 | 《地球的夜晚》 · S01E01 · Moonlit Plains | `distant galaxies light up the` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=night-on-earth-2020&episode=s01e01>) |
| 08-09 | 书籍与散文 | 《了不起的盖茨比》 | `on boats against the current` | [作品原文](<https://www.gutenberg.org/cache/epub/64317/pg64317-images.html>) |
| 08-10 | 电影 | 《初恋这首情歌》 | `you're okay with your sadness` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=sing-street>) |
| 08-11 | 剧集 | 《尝试》 · S04E05 · Mother's Day | `work together without it descending` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=trying-2020&episode=s04e05>) |
| 08-12 | 动画 | 《驯龙高手》 | `him and i saw myself` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=how-to-train-your-dragon>) |
| 08-13 | 纪录片 | 《地球的夜晚》 · S01E04 · Dark Seas | `light from the town spills` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=night-on-earth-2020&episode=s01e04>) |
| 08-14 | 书籍与散文 | 《绿野仙踪》 | `courage is in facing danger` | [作品原文](<https://www.gutenberg.org/cache/epub/55/pg55-images.html>) |
| 08-15 | 电影 | 《时空恋旅人》 | `my extraordinary ordinary life` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=about-time>) |
| 08-16 | 剧集 | 《寻宝搭档》 · S01E06 · Episode 6 | `highest point of the landscape` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=detectorists-2014&episode=s01e06>) |
| 08-17 | 动画 | 《降世神通：最后的气宗》 · S02E02 · The Cave of Two Lovers | `little something about not letting` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=avatar-the-last-airbender&episode=s02e02>) |
| 08-18 | 纪录片 | 《披头士：回归》 · S01E01 · Part 1: Days 1-7 | `perfect acoustic place by the` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=the-beatles-get-back-2021&episode=s01e01>) |
| 08-19 | 书籍与散文 | 《吉檀迦利》 | `clouds heap upon clouds` | [作品原文](<https://www.gutenberg.org/cache/epub/7164/pg7164-images.html>) |
| 08-20 | 电影 | 《星际穿越》 | `the one thing we're capable` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=interstellar>) |
| 08-21 | 剧集 | 《小小安妮》 · S03E10 · The Better Feeling of My Heart | `you will cherish this place` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=anne-2017&episode=s03e10>) |
| 08-22 | 动画 | 《花园墙外》 · S01E05 · Mad Love | `savor the the quiet tranquility` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=over-the-garden-wall-2014&episode=s01e05>) |
| 08-23 | 纪录片 | 《美国大师》 · Ani Liu: Eye Heart Womb | `look at the night sky` | [PBS 官方字幕](<https://www.pbs.org/video/ani-liu-eye-heart-womb-8sznel/>) |
| 08-24 | 书籍与散文 | 《安妮的少女时代》 | `souls were like flowers` | [作品原文](<https://www.gutenberg.org/cache/epub/47/pg47-images.html>) |
| 08-25 | 电影 | 《过往人生》 | `been trying to learn korean` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=past-lives>) |
| 08-26 | 剧集 | 《足球教练》 · S03E06 · Sunflowers | `does seem lovely but maybe` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=ted-lasso-2020&episode=s03e06>) |
| 08-27 | 动画 | 《智能大反攻》 | `get a friend for life` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=the-mitchells-vs-the-machines>) |
| 08-28 | 纪录片 | 《地球的夜晚》 · S01E00 · . Shot in the Dark | `showing us a familiar animal` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=night-on-earth-2020&episode=s01e00>) |
| 08-29 | 书籍与散文 | 《米德尔马契》 | `what do we live for` | [作品原文](<https://www.gutenberg.org/cache/epub/145/pg145-images.html>) |
| 08-30 | 电影 | 《超时空接触》 | `if it is just us` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=contact>) |
| 08-31 | 剧集 | 《尝试》 · S05E01 · Rollercoaster | `move forward together with honesty` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=trying-2020&episode=s05e01>) |

### 9 月

| 日期 | 类别 | 作品与位置 | 定位词 | 来源 |
| --- | --- | --- | --- | --- |
| 09-01 | 动画 | 《小王子》 | `was scarcely bigger than himself` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=the-little-prince>) |
| 09-02 | 纪录片 | 《街头绝味：亚洲》 · S01E05 · Chiayi, Taiwan | `remember the flavor of chiayi` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=street-food-2019&episode=s01e05>) |
| 09-03 | 书籍与散文 | 《绿山墙的安妮》 | `we just skipped` | [作品原文](<https://www.gutenberg.org/cache/epub/45/pg45-images.html>) |
| 09-04 | 电影 | 《布达佩斯大饭店》 | `my dear friend and prot` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=the-grand-budapest-hotel>) |
| 09-05 | 剧集 | 《万物生灵》 · S05E03 · Homecoming | `think it'd be nice if` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=all-creatures-great-and-small-2020&episode=s05e03>) |
| 09-06 | 动画 | 《寻梦环游记》 | `forget how much your family` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=coco>) |
| 09-07 | 纪录片 | 《美国大师》 · Stankface Standing Soldier: The Rise of Mato Wayuhi | `children learn it and keep` | [PBS 官方字幕](<https://www.pbs.org/video/stankface-standing-soldier-the-rise-of-mato-wayuhi-clbck7/>) |
| 09-08 | 书籍与散文 | 《瓦尔登湖》 | `found the companion` | [作品原文](<https://www.gutenberg.org/cache/epub/205/pg205-images.html>) |
| 09-09 | 电影 | 《壁花少年》 | `said you listen and understand` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=perks-of-being-a-wallflower-the>) |
| 09-10 | 剧集 | 《某人某地》 · S01E01 · BFD | `what it's worth uh it's` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=somebody-somewhere-2022&episode=s01e01>) |
| 09-11 | 动画 | 《宇宙小子》 · S03E04 · Barn Mates | `heart your feelings will reach` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=steven-universe-2013&episode=s03e04>) |
| 09-12 | 纪录片 | 《头脑解密》 · S01E01 · Memory | `some moments feel so important` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=the-mind-explained-2019&episode=s01e01>) |
| 09-13 | 书籍与散文 | 《傲慢与偏见》 | `as its remembrance` | [作品原文](<https://www.gutenberg.org/cache/epub/1342/pg1342-images.html>) |
| 09-14 | 电影 | 《布鲁克林》 | `the first sound i hear` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=brooklyn>) |
| 09-15 | 剧集 | 《寻宝搭档》 · S03E06 · Series 3, Episode 6 | `lived and find the buildings` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=detectorists-2014&episode=s03e06>) |
| 09-16 | 动画 | 《蜘蛛侠：纵横宇宙》 | `woven together in a beautiful` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=spider-man-across-the-spider-verse>) |
| 09-17 | 纪录片 | 《街头绝味：亚洲》 · S01E06 · Seoul, South Korea | `stories always start with failure` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=street-food-2019&episode=s01e06>) |
| 09-18 | 书籍与散文 | 《劝导》 | `you pierce my soul` | [作品原文](<https://www.gutenberg.org/cache/epub/105/pg105-images.html>) |
| 09-19 | 电影 | 《诺丁山》 | `my friend max is cooking` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=notting-hill>) |
| 09-20 | 剧集 | 《小学风云》 · S05E02 · Cheating | `fostering a healthy atmosphere and` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=abbott-elementary-2021&episode=s05e02>) |
| 09-21 | 动画 | 《小熊维尼历险记》 | `giving owl his grand home` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=the-many-adventures-of-winnie-the-pooh>) |
| 09-22 | 纪录片 | 《美国大师》 · Writer Hernan Diaz on “Ply” and the Limits of Identity | `end of a historical period` | [PBS 官方字幕](<https://www.pbs.org/video/writer-hernan-diaz-on-ply-and-the-limits-of-identity-nb8gq6/>) |
| 09-23 | 书籍与散文 | 《小妇人》 | `have regular hours` | [作品原文](<https://www.gutenberg.org/cache/epub/514/pg514-images.html>) |
| 09-24 | 电影 | 《国王的演讲》 | `give them faith in their` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=the-kings-speech>) |
| 09-25 | 剧集 | 《化学课》 · S01E06 · Poirot | `like to announce a change` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=lessons-in-chemistry-2023&episode=s01e06>) |
| 09-26 | 动画 | 《希尔达》 · S03E07 · Chapter 7: Strange Frequencies | `place have them really listen` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=hilda-2018&episode=s03e07>) |
| 09-27 | 纪录片 | 《小小世界》 · S02E01 · Meadow | `gives plants a chance to` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=tiny-world-2020&episode=s02e01>) |
| 09-28 | 书籍与散文 | 《醉翁亭记》 | `日出而林霏开` | [古籍原文](<https://zh.wikisource.org/zh-hans/%E9%86%89%E7%BF%81%E4%BA%AD%E8%A8%98>) |
| 09-29 | 电影 | 《杀死一只知更鸟》 | `consider things from his point` | [台词摘录](<https://en.wikiquote.org/wiki/To_Kill_a_Mockingbird_(film)>) |
| 09-30 | 剧集 | 《吉尔莫女孩》 · S07E22 · Bon Voyage | `impart my wisdom about work` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=gilmore-girls&episode=s07e22>) |

### 10 月

| 日期 | 类别 | 作品与位置 | 定位词 | 来源 |
| --- | --- | --- | --- | --- |
| 10-01 | 动画 | 《小熊维尼》 | `bestow this pot of honey` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=winnie-the-pooh>) |
| 10-02 | 纪录片 | 《主厨的餐桌》 · S01E01 · Massimo Bottura | `it's about the art` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=chefs-table-2015&episode=s01e01>) |
| 10-03 | 书籍与散文 | 《米德尔马契》 | `growing good of the world` | [作品原文](<https://www.gutenberg.org/cache/epub/145/pg145-images.html>) |
| 10-04 | 电影 | 《杯酒人生》 | `needs constant care and attention` | [台词摘录](<https://en.wikiquote.org/wiki/Sideways>) |
| 10-05 | 剧集 | 《吉尔莫女孩》 · S01E15 · Christopher Returns | `and sunshine every waking hour` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=gilmore-girls&episode=s01e15>) |
| 10-06 | 动画 | 《岁月的童话》 | `people say you work in` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=only-yesterday>) |
| 10-07 | 纪录片 | 《主厨的餐桌》 · S01E02 · Dan Barber | `you don't have good ingredients` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=chefs-table-2015&episode=s01e02>) |
| 10-08 | 书籍与散文 | 《一间自己的房间》 | `woman must have money and` | [作品原文](<https://gutenberg.net.au/ebooks02/0200791h.html>) |
| 10-09 | 电影 | 《爱乐之城》 | `other people are passionate about` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=la-la-land>) |
| 10-10 | 剧集 | 《某人某地》 · S02E07 · To Ed | `reason you change those crops` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=somebody-somewhere-2022&episode=s02e07>) |
| 10-11 | 动画 | 《蜘蛛侠：平行宇宙》 | `it's a leap of faith` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=spider-man-into-the-spider-verse>) |
| 10-12 | 纪录片 | 《美国大师》 · The Many Passions of Matteo Lane | `enjoy the process of making` | [PBS 官方字幕](<https://www.pbs.org/video/the-many-passions-of-matteo-lane-e1eu6f/>) |
| 10-13 | 书籍与散文 | 《小妇人》 | `want to do` | [作品原文](<https://www.gutenberg.org/cache/epub/514/pg514-images.html>) |
| 10-14 | 电影 | 《奇迹男孩》 | `between being right or being` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=wonder>) |
| 10-15 | 剧集 | 《心跳漏一拍》 · S03E02 · Home | `and remember bad grades aren't` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=heartstopper-2022&episode=s03e02>) |
| 10-16 | 动画 | 《狼行者》 | `we need to work together` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=wolfwalkers>) |
| 10-17 | 纪录片 | 《光影与魔法》 · S01E06 · No More Pretending You're Dinosaurs | `painted him from toe to` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=light-magic-2022&episode=s01e06>) |
| 10-18 | 书籍与散文 | 《曼斯菲尔德庄园》 | `to sit in the shade` | [作品原文](<https://www.gutenberg.org/cache/epub/141/pg141-images.html>) |
| 10-19 | 电影 | 《相助》 | `going to have a writer` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=help-the>) |
| 10-20 | 剧集 | 《德雷尔一家》 · S04E01 · Season 4, Episode 1 | `be left in peace please` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=the-durrells-2016&episode=s04e01>) |
| 10-21 | 动画 | 《熊的传说》 | `let love guide your actions` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=brother-bear>) |
| 10-22 | 纪录片 | 《街头绝味：亚洲》 · S01E03 · Delhi, India | `back to a beautiful place` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=street-food-2019&episode=s01e03>) |
| 10-23 | 书籍与散文 | 《醉翁亭记》 | `风霜高洁` | [古籍原文](<https://zh.wikisource.org/zh-hans/%E9%86%89%E7%BF%81%E4%BA%AD%E8%A8%98>) |
| 10-24 | 电影 | 《跳出我天地》 | `like there's a fire in` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=billy-elliot>) |
| 10-25 | 剧集 | 《我们这一天》 · S03E13 · Our Little Island Girl | `fancy paper and begin mailing` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=this-is-us-2016&episode=s03e13>) |
| 10-26 | 动画 | 《宇宙小子》 · S02E15 · Keystone Motel | `keep looking into the future` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=steven-universe-2013&episode=s02e15>) |
| 10-27 | 纪录片 | 《主厨的餐桌》 · S01E05 · Ben Shewry | `the things that really matter` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=chefs-table-2015&episode=s01e05>) |
| 10-28 | 书籍与散文 | 《福尔摩斯探案集·冒险史》 | `but you do not observe` | [作品原文](<https://www.gutenberg.org/cache/epub/1661/pg1661-images.html>) |
| 10-29 | 电影 | 《雨果》 | `the entire world was one` | [台词摘录](<https://en.wikiquote.org/wiki/Hugo_(film)>) |
| 10-30 | 剧集 | 《足球教练》 · S03E10 · International Break | `story a little less motivational` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=ted-lasso-2020&episode=s03e10>) |
| 10-31 | 动画 | 《花园墙外》 · S01E09 · Into the Unknown | `keep hearing ribbiting around town` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=over-the-garden-wall-2014&episode=s01e09>) |

### 11 月

| 日期 | 类别 | 作品与位置 | 定位词 | 来源 |
| --- | --- | --- | --- | --- |
| 11-01 | 纪录片 | 《冰冻星球Ⅱ》 · S01E03 · Frozen Peaks | `giant lobelias spread their leaves` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=frozen-planet-ii-2022&episode=s01e03>) |
| 11-02 | 书籍与散文 | 《小妇人》 | `a better possession` | [作品原文](<https://www.gutenberg.org/cache/epub/514/pg514-images.html>) |
| 11-03 | 电影 | 《当幸福来敲门》 | `you got a dream` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=pursuit-of-happyness-the>) |
| 11-04 | 剧集 | 《万物生灵》 · S02E02 · Semper Progrediens | `there's something here worth staying` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=all-creatures-great-and-small-2020&episode=s02e02>) |
| 11-05 | 动画 | 《了不起的狐狸爸爸》 | `and we'll eat together` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=fantastic-mr-fox>) |
| 11-06 | 纪录片 | 《地球脉动Ⅲ》 · S01E06 · Extremes | `trapped by the tree canopy` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=planet-earth-iii-2023&episode=s01e06>) |
| 11-07 | 书籍与散文 | 《圣诞颂歌》 | `so irresistibly contagious` | [作品原文](<https://www.gutenberg.org/cache/epub/46/pg46-images.html>) |
| 11-08 | 电影 | 《涉外大饭店》 | `everything will be all right` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=best-exotic-marigold-hotel-the>) |
| 11-09 | 剧集 | 《某人某地》 · S02E05 · NMB NMP | `but happy birth happy birthday` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=somebody-somewhere-2022&episode=s02e05>) |
| 11-10 | 动画 | 《探险活宝》 · S06E32 · Friends Forever | `quiet guy who just listens` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=adventure-time&episode=s06e32>) |
| 11-11 | 纪录片 | 《光影与魔法》 · S01E01 · Gang of Outsiders | `spent two years trying to` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=light-magic-2022&episode=s01e01>) |
| 11-12 | 书籍与散文 | 《简·爱》 | `appears to me too short` | [作品原文](<https://www.gutenberg.org/cache/epub/1260/pg1260-images.html>) |
| 11-13 | 电影 | 《红粉联盟》 | `the hard is what makes` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=league-of-their-own-a>) |
| 11-14 | 剧集 | 《诊疗中》 · S03E05 · Hold Your Horsies | `small talk but you started` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=shrinking-2023&episode=s03e05>) |
| 11-15 | 动画 | 《你想活出怎样的人生》 | `time has come to let` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=the-boy-and-the-heron>) |
| 11-16 | 纪录片 | 《美国大师》 · Sarah McLachlan: Making Music to Connect and Heal | `happy memories i have from` | [PBS 官方字幕](<https://www.pbs.org/video/sarah-mclachlan-making-music-to-connect-and-heal-hz0nnq/>) |
| 11-17 | 书籍与散文 | 《双城记》 | `was the best of times` | [作品原文](<https://www.gutenberg.org/cache/epub/98/pg98-images.html>) |
| 11-18 | 电影 | 《点球成金》 | `work within the constraints we` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=moneyball>) |
| 11-19 | 剧集 | 《寻宝搭档》 · S01E01 · Episode 1 | `come around mine i'll knock` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=detectorists-2014&episode=s01e01>) |
| 11-20 | 动画 | 《玩具总动员2》 | `real treasures are your friends` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=toy-story-2>) |
| 11-21 | 纪录片 | 《头脑解密》 · S01E04 · Mindfulness | `feel as light and free` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=the-mind-explained-2019&episode=s01e04>) |
| 11-22 | 书籍与散文 | 《绿山墙的安妮》 | `can imagine about` | [作品原文](<https://www.gutenberg.org/cache/epub/45/pg45-images.html>) |
| 11-23 | 电影 | 《光辉岁月》 | `long way to smooth things` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=remember-the-titans>) |
| 11-24 | 剧集 | 《我们这一天》 · S02E02 · A Manny-Splendored Thing | `little bit longer though bug` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=this-is-us-2016&episode=s02e02>) |
| 11-25 | 动画 | 《玩具总动员4》 | `place to put your pencils` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=toy-story-4>) |
| 11-26 | 纪录片 | 《头脑解密》 · S02E03 · Personality | `make all sorts of memories` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=the-mind-explained-2019&episode=s02e03>) |
| 11-27 | 书籍与散文 | 《玫瑰花开》 | `the religion of our sisterhood` | [作品原文](<https://www.gutenberg.org/cache/epub/2787/pg2787-images.html>) |
| 11-28 | 电影 | 《心灵驿站》 | `they look at old photographs` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=the-station-agent>) |
| 11-29 | 剧集 | 《化学课》 · S01E02 · Her and Him | `not because you are pretty` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=lessons-in-chemistry-2023&episode=s01e02>) |
| 11-30 | 动画 | 《养家之人》 | `old woman by the time` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=the-breadwinner>) |

### 12 月

| 日期 | 类别 | 作品与位置 | 定位词 | 来源 |
| --- | --- | --- | --- | --- |
| 12-01 | 纪录片 | 《冰冻星球》 · S01E07 · On Thin Ice | `glaciers have flowed out across` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=frozen-planet-2011&episode=s01e07>) |
| 12-02 | 书籍与散文 | 《圣诞颂歌》 | `will live in` | [作品原文](<https://www.gutenberg.org/cache/epub/46/pg46-images.html>) |
| 12-03 | 电影 | 《恋爱假期》 | `need some peace and quiet` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=the-holiday>) |
| 12-04 | 剧集 | 《足球教练》 · S01E09 · All Apologies | `your dream so we're good` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=ted-lasso-2020&episode=s01e09>) |
| 12-05 | 动画 | 《穿靴子的猫2》 | `one life spent with you` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=puss-in-boots-the-last-wish>) |
| 12-06 | 纪录片 | 《史前星球》 · S02E01 · Islands | `fresh snow muffles the sound` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=prehistoric-planet-2022&episode=s02e01>) |
| 12-07 | 书籍与散文 | 《瓦尔登湖》 | `one advances confidently` | [作品原文](<https://www.gutenberg.org/cache/epub/205/pg205-images.html>) |
| 12-08 | 电影 | 《肖申克的救赎》 | `hope is a good thing` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=shawshank-redemption-the>) |
| 12-09 | 剧集 | 《善地》 · S04E13 · Whenever You're Ready | `the wisdom of the universe` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=the-good-place-2016&episode=s04e13>) |
| 12-10 | 动画 | 《守护者联盟》 | `this wonder is what i` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=rise-of-the-guardians>) |
| 12-11 | 纪录片 | 《冰冻星球Ⅱ》 · S01E05 · Frozen Lands | `solar particles from space` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=frozen-planet-ii-2022&episode=s01e05>) |
| 12-12 | 书籍与散文 | 《小妇人》 | `never will forget` | [作品原文](<https://www.gutenberg.org/cache/epub/514/pg514-images.html>) |
| 12-13 | 电影 | 《阿波罗13号》 | `work the problem people` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=apollo-13>) |
| 12-14 | 剧集 | 《万物生灵》 · S04E01 · Broodiness | `putting another parcel together for` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=all-creatures-great-and-small-2020&episode=s04e01>) |
| 12-15 | 动画 | 《1/2的魔法》 | `speak from your heart's fire` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=onward>) |
| 12-16 | 纪录片 | 《冰冻星球Ⅱ》 · S01E06 · Our Frozen Planet | `excellent place for giving birth` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=frozen-planet-ii-2022&episode=s01e06>) |
| 12-17 | 书籍与散文 | 《圣诞颂歌》 | `space of regret` | [作品原文](<https://www.gutenberg.org/cache/epub/46/pg46-images.html>) |
| 12-18 | 电影 | 《浓情巧克力》 | `go around measuring our goodness` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=chocolat>) |
| 12-19 | 剧集 | 《尝试》 · S05E04 · The Hurricane | `chipmunks know that you're scared` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=trying-2020&episode=s05e04>) |
| 12-20 | 动画 | 《降世神通：最后的气宗》 · S02E20 · The Crossroads of Destiny | `can't always see the light` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=avatar-the-last-airbender&episode=s02e20>) |
| 12-21 | 纪录片 | 《冰冻星球Ⅱ》 · S01E02 · Frozen Ocean | `spring turns to summer life` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=frozen-planet-ii-2022&episode=s01e02>) |
| 12-22 | 书籍与散文 | 《飞鸟集》 | `life be beautiful` | [作品原文](<https://www.gutenberg.org/cache/epub/6524/pg6524-images.html>) |
| 12-23 | 电影 | 《真爱至上》 | `love actually is all around` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=love-actually>) |
| 12-24 | 剧集 | 《化学课》 · S01E05 · CH3COOH | `huge family waiting at home` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=lessons-in-chemistry-2023&episode=s01e05>) |
| 12-25 | 动画 | 《克劳斯：圣诞节的秘密》 | `selfless act always sparks another` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=klaus>) |
| 12-26 | 纪录片 | 《徒手攀岩》 | `learn that about your self` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=free-solo>) |
| 12-27 | 书籍与散文 | 《瓦尔登湖》 | `that day dawns` | [作品原文](<https://www.gutenberg.org/cache/epub/205/pg205-images.html>) |
| 12-28 | 电影 | 《遗愿清单》 | `life brought joy to others` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=bucket-list-the>) |
| 12-29 | 剧集 | 《尝试》 · S05E08 · WoodScott | `edge of tomorrow with hope` | [字幕转录](<https://www.springfieldspringfield.co.uk/view_episode_scripts.php?tv-show=trying-2020&episode=s05e08>) |
| 12-30 | 动画 | 《千与千寻》 | `the river was called` | [字幕转录](<https://www.springfieldspringfield.co.uk/movie_script.php?movie=spirited-away>) |
| 12-31 | 纪录片 | 《美国大师》 · Lani B. Supreme: Legacy | `my music is about showing` | [PBS 官方字幕](<https://www.pbs.org/video/lani-b-supreme-legacy-hpjbqq/>) |
