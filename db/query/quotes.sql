-- name: GetSecurity :one
select id, market, symbol, name, created_at, updated_at
from securities
where id = $1;

-- name: ListSecuritiesWithQuotes :many
select s.id,
       s.market,
       s.symbol,
       s.name,
       s.created_at,
       s.updated_at,
       q.security_id    as quote_security_id,
       q.price          as quote_price,
       q.change_amount  as quote_change_amount,
       q.change_percent as quote_change_percent,
       q.quote_time     as quote_quote_time,
       q.updated_at     as quote_updated_at
from securities s
         left join quotes q on q.security_id = s.id
where (s.symbol ILIKE '%' || sqlc.arg('keyword')::text || '%'
    or s.name ILIKE '%' || sqlc.arg('keyword')::text || '%')
  and s.market = sqlc.arg('market')::text
order by s.market, s.symbol LIMIT sqlc.arg('limit_rows');

-- name: GetSecurityWithQuote :one
select s.id,
       s.market,
       s.symbol,
       s.name,
       s.created_at,
       s.updated_at,
       q.security_id    as quote_security_id,
       q.price          as quote_price,
       q.change_amount  as quote_change_amount,
       q.change_percent as quote_change_percent,
       q.quote_time     as quote_quote_time,
       q.updated_at     as quote_updated_at
from securities s
         left join quotes q on q.security_id = s.id
where s.id = $1;

-- name: GetQuote :one
select security_id, price, change_amount, change_percent, quote_time, created_at, updated_at
from quotes
where security_id = $1;

-- name: UpsertQuote :one
insert into quotes (security_id,
                    price,
                    change_amount,
                    change_percent,
                    quote_time)
values ($1,
        $2,
        $3,
        $4,
        $5) on CONFLICT (security_id) DO
update SET price = EXCLUDED.price, change_amount = EXCLUDED.change_amount, change_percent = EXCLUDED.change_percent, quote_time = EXCLUDED.quote_time, updated_at = now() RETURNING security_id, price, change_amount, change_percent, quote_time, created_at, updated_at;
