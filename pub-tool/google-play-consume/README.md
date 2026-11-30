# Google Play 仅 consume（不发币）

用于 consumable 卡在「已拥有此商品」时，用 CMS 服务账号调用 Play API `consume`。

```bash
python3 consume_product.py \
  --sa-json /path/to/service-account.json \
  --sku coins_60 \
  --order-id GPA.xxxx-xxxx-xxxx-xxxxx
```

也可直接传 `--token`（跳过 `orders.get`）。

依赖：`pip install google-api-python-client google-auth`