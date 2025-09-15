CREATE TABLE orders
(
    order_uid varchar(50) PRIMARY KEY DEFAULT gen_random_uuid(),
    track_number varchar(100) not null,
    entry varchar(20) not null,
    locale varchar(5) not null,
    internal_signature varchar(100) not null,
    customer_id varchar(50) not null,
    delivery_service varchar(50) not null,
    shardkey varchar(10) not null,
    sm_id int not null,
    date_created TIMESTAMPTZ not null DEFAULT now(),
    oof_shard varchar(10) not null
);

CREATE TABLE deliveries
(
    order_uid varchar(50) REFERENCES orders(order_uid) not null,
    name varchar(100) not null,
    phone varchar(20) not null,
    zip varchar(20) not null,
    city varchar(50) not null,
    address varchar(100) not null,
    region varchar(50) not null,
    email varchar(50) not null
);

CREATE TABLE payments 
(
    order_uid varchar(50) REFERENCES orders(order_uid) not null,
    transaction varchar(100) not null,
    request_id varchar(100) not null,
    currency varchar(5) not null,
    provider varchar(20) not null,
    amount int not null,
    payment_dt int not null,
    bank varchar(20) not null,
    delivery_cost int not null,
    goods_total int not null,
    custom_fee int not null
);

CREATE TABLE order_items
(
    order_uid varchar(50) REFERENCES orders(order_uid) not null,
    chrt_id int PRIMARY KEY,
    track_number varchar(100) not null,
    price int not null,
    rid varchar(100) not null,
    name varchar(100) not null,
    sale int not null,
    size varchar(10) not null,
    total_price int not null,
    nm_id int not null,
    brand varchar(50) not null,
    status int not null
);