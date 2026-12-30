# MCP wire sizes

Run `go test -count=1 -v -run '^TestMCPToolSizes$' ./internal/mcp`. The 0227 comparison uses
the same probe on 756058e and on the optimized server. The original set comes from the
0195 registry at 8147eed. Both runs require byte-identical stdio and authenticated
HTTP tool lists. The calls run on stdio without reading hints. Empty local storage,
no providers or credentials, only required fields, first enums and confirmations off.
An error sample measures the typed rejection. A success sample measures the empty
or default response. These are regression fixtures, not limits on books, images,
populated libraries or the number of tokens any client chooses to include.

Values are UTF-8 bytes before / after. Description counts decoded text. Schemas,
whole descriptors and call results count the actual JSON values, excluding outer
RPC frames, separators and transport headers. Zero schema means absent. The SDK
keeps structured success and text fallback. Errors retain the typed wire error
and omit the SDK's empty success object. Caps round up to 64 bytes with one
additional block of headroom. Review and extend the table with each new tool.

0232 added the `create_confirmed` action to two tools within the existing caps.
The new description, input, output, error and descriptor sizes are 238, 1145,
2315, 181 and 3875 for `write_relation` and 227, 902, 702, 170 and 2006 for
`write_origin`. The comparison below stays pinned to 0227.

| Set | Description | Input | Output | Result | Descriptor |
| --- | --- | --- | --- | --- | --- |
| Original 26 | 8956/4177 | 19429/18724 | 63625/63625 | 6753/4160 | 96531/91034 |
| Added 43 | 12453/9475 | 16739/16739 | 73674/73674 | 12124/7170 | 110552/107568 |
| All 69 | 21409/13652 | 36168/35463 | 137299/137299 | 18877/11330 | 207083/198602 |

| Tool | Set | Description | Input | Output | Result | Descriptor | Outcome | Descriptor cap | Result cap |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| bind_library_source | added | 201/201 | 351/351 | 551/551 | 303/160 | 1286/1285 | error | 1408 | 256 |
| bind_release | original | 339/102 | 639/599 | 441/441 | 285/148 | 1595/1318 | error | 1408 | 256 |
| change_bookmark | added | 181/181 | 1378/1378 | 143/143 | 223/180 | 1881/1880 | error | 1984 | 256 |
| change_watch | added | 305/305 | 344/344 | 2815/2815 | 310/179 | 3639/3639 | error | 3712 | 256 |
| clear_artwork_cache | added | 157/157 | 157/157 | 228/228 | 218/153 | 725/725 | error | 832 | 256 |
| confirm_edits | added | 213/213 | 679/679 | 997/997 | 279/195 | 2065/2065 | error | 2176 | 320 |
| confirm_watch | added | 247/247 | 340/340 | 2815/2815 | 310/179 | 3578/3578 | error | 3648 | 256 |
| create_download_job | added | 179/179 | 444/444 | 1198/1198 | 357/140 | 2003/2003 | error | 2112 | 256 |
| create_entry | original | 556/250 | 1785/1710 | 932/932 | 266/179 | 3448/3067 | error | 3136 | 256 |
| create_translation_draft | added | 173/173 | 351/351 | 937/937 | 440/178 | 1649/1649 | error | 1728 | 256 |
| discover_book | added | 194/194 | 188/188 | 583/583 | 240/153 | 1141/1141 | error | 1216 | 256 |
| export_book | added | 365/365 | 1141/1141 | 1505/1505 | 178/155 | 3185/3185 | error | 3264 | 256 |
| find_missing_artwork | added | 144/144 | 115/115 | 1114/1114 | 223/153 | 1555/1555 | error | 1664 | 256 |
| get_artwork_image | added | 312/97 | 268/268 | 0/0 | 153/153 | 744/529 | error | 640 | 256 |
| get_artwork_preview | added | 324/92 | 232/232 | 0/0 | 153/153 | 722/490 | error | 576 | 256 |
| get_book_status | added | 705/705 | 331/331 | 7363/7363 | 537/166 | 8576/8576 | error | 8640 | 256 |
| get_change | added | 130/130 | 105/105 | 2495/2495 | 370/131 | 2903/2903 | error | 3008 | 256 |
| get_download_plan | added | 173/173 | 277/277 | 2117/2117 | 447/155 | 2747/2747 | error | 2816 | 256 |
| get_edition | original | 200/74 | 164/164 | 7698/7698 | 389/148 | 8236/8110 | error | 8192 | 256 |
| get_history | original | 307/132 | 227/227 | 219/219 | 234/170 | 927/752 | error | 832 | 256 |
| get_library_edition | added | 502/186 | 132/132 | 10521/10521 | 521/148 | 11337/11021 | error | 11136 | 256 |
| get_library_job | added | 312/119 | 124/124 | 1198/1198 | 372/155 | 1812/1619 | error | 1728 | 256 |
| get_library_source | added | 544/228 | 606/606 | 1779/1779 | 326/155 | 3110/2794 | error | 2880 | 256 |
| get_library_status | added | 377/144 | 62/62 | 401/401 | 364/364 | 1021/788 | ok | 896 | 448 |
| get_library_translation_progress | added | 275/124 | 132/132 | 269/269 | 237/155 | 871/720 | error | 832 | 256 |
| get_library_work | added | 454/175 | 126/126 | 12803/12803 | 334/145 | 13562/13283 | error | 13376 | 256 |
| get_reading_position | added | 154/154 | 235/235 | 820/820 | 241/129 | 1392/1392 | error | 1472 | 256 |
| get_release_binding | original | 83/39 | 170/170 | 0/0 | 92/92 | 419/375 | ok | 448 | 192 |
| get_watch_history | added | 490/490 | 273/273 | 1110/1110 | 365/179 | 2052/2052 | error | 2176 | 256 |
| get_watch_status | added | 475/475 | 273/273 | 2815/2815 | 310/179 | 3741/3741 | error | 3840 | 256 |
| get_work | original | 111/48 | 155/155 | 2136/2136 | 309/145 | 2573/2510 | error | 2624 | 256 |
| import_inbox | added | 179/179 | 219/219 | 359/359 | 240/152 | 933/932 | error | 1024 | 256 |
| import_releases | original | 387/136 | 144/144 | 603/603 | 257/162 | 1313/1062 | error | 1152 | 256 |
| import_translation | added | 232/232 | 590/590 | 937/937 | 433/171 | 1941/1941 | error | 2048 | 256 |
| list_activity | original | 291/291 | 334/334 | 219/219 | 148/148 | 1020/1020 | ok | 1088 | 256 |
| list_artwork_providers | added | 295/92 | 62/62 | 432/432 | 192/153 | 974/771 | error | 896 | 256 |
| list_bookmarks | added | 152/152 | 118/118 | 868/868 | 177/129 | 1315/1315 | error | 1408 | 256 |
| list_changes | added | 211/211 | 360/360 | 1854/1854 | 252/252 | 2600/2600 | ok | 2688 | 320 |
| list_inbox | added | 70/70 | 46/46 | 352/352 | 210/155 | 641/641 | error | 768 | 256 |
| list_library_translations | added | 326/152 | 316/316 | 644/644 | 193/155 | 1474/1300 | error | 1408 | 256 |
| list_pending_imports | original | 199/76 | 150/150 | 219/219 | 148/148 | 751/628 | ok | 704 | 256 |
| list_related | original | 250/120 | 241/241 | 494/494 | 168/168 | 1160/1030 | ok | 1152 | 256 |
| list_releases | original | 277/155 | 221/221 | 219/219 | 148/148 | 893/771 | ok | 896 | 256 |
| list_watches | added | 417/417 | 62/62 | 691/691 | 204/204 | 1344/1344 | ok | 1408 | 320 |
| preview_edits | added | 279/279 | 469/469 | 2069/2069 | 216/179 | 2993/2993 | error | 3072 | 256 |
| preview_inbox | added | 295/295 | 314/314 | 821/821 | 244/187 | 1606/1606 | error | 1728 | 256 |
| preview_watch | added | 137/137 | 190/190 | 2815/2815 | 310/179 | 3317/3317 | error | 3392 | 256 |
| read_original | added | 736/325 | 1129/1129 | 1320/1320 | 248/145 | 3361/2950 | error | 3072 | 256 |
| read_translation | added | 312/312 | 748/748 | 1668/1668 | 232/155 | 2907/2907 | error | 3008 | 256 |
| rebind_release | original | 255/93 | 639/599 | 441/441 | 285/148 | 1513/1310 | error | 1408 | 256 |
| record_progress | original | 655/279 | 954/914 | 7698/7698 | 468/227 | 9486/9069 | error | 9152 | 320 |
| record_rating | original | 338/160 | 805/765 | 7698/7698 | 389/148 | 9018/8799 | error | 8896 | 256 |
| request_downloads | added | 229/229 | 530/530 | 300/300 | 239/155 | 1240/1239 | error | 1344 | 256 |
| resolve_addition | original | 358/151 | 997/962 | 580/580 | 279/179 | 2114/1872 | error | 1984 | 256 |
| retract_progress | original | 345/129 | 708/668 | 7698/7698 | 389/148 | 8931/8674 | error | 8768 | 256 |
| revoke_release | original | 209/101 | 581/541 | 0/0 | 194/194 | 952/803 | error | 896 | 320 |
| search_artwork | added | 424/169 | 879/879 | 673/673 | 193/153 | 2152/1897 | error | 1984 | 256 |
| search_library | original | 312/161 | 1787/1787 | 219/219 | 148/148 | 2495/2344 | ok | 2432 | 256 |
| select_artwork | added | 150/150 | 357/357 | 159/159 | 208/153 | 844/843 | error | 960 | 256 |
| set_acquisition_policy | added | 137/137 | 275/275 | 315/315 | 255/146 | 912/912 | error | 1024 | 256 |
| set_consumption | original | 465/166 | 855/815 | 7698/7698 | 389/148 | 9197/8857 | error | 8960 | 256 |
| set_intention | original | 356/156 | 841/801 | 7698/7698 | 389/148 | 9072/8831 | error | 8896 | 256 |
| set_reading_position | added | 286/286 | 1411/1411 | 820/820 | 267/155 | 2701/2700 | error | 2816 | 256 |
| set_tag | original | 315/167 | 726/686 | 0/0 | 181/181 | 1196/1007 | error | 1088 | 256 |
| update_catalog | original | 633/360 | 2234/2159 | 0/0 | 150/150 | 3029/2680 | error | 2752 | 256 |
| write_note | original | 396/209 | 915/875 | 0/0 | 193/193 | 1469/1241 | error | 1344 | 320 |
| write_origin | original | 483/210 | 923/883 | 702/702 | 222/170 | 2284/1970 | error | 2048 | 256 |
| write_reference | original | 341/175 | 1068/1028 | 7698/7698 | 382/141 | 9286/9079 | error | 9152 | 256 |
| write_relation | original | 495/237 | 1166/1126 | 2315/2315 | 251/181 | 4154/3855 | error | 3968 | 256 |
| confirm_access | 0242 | —/148 | —/571 | —/346 | —/158 | —/1243 | error | 1344 | 256 |
| get_access | 0242 | —/143 | —/89 | —/990 | —/242 | —/1395 | ok | 1472 | 320 |
| preview_access | 0242 | —/173 | —/301 | —/437 | —/400 | —/1088 | ok | 1152 | 512 |
| decide_proposal | 0231 | —/157 | —/258 | —/2848 | —/163 | —/3441 | error | 3520 | 256 |
| list_proposals | 0231 | —/147 | —/116 | —/2999 | —/86 | —/3439 | ok | 3520 | 192 |
| propose_edits | 0231 | —/159 | —/480 | —/2848 | —/160 | —/3664 | error | 3776 | 256 |
