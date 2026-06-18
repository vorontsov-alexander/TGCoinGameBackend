package repository

func FindOrCreateUserByTelegramQuery() string {
	const query = `
	INSERT INTO users (telegram_id, username, created_at)
	VALUES ($1, $2, now())
	ON CONFLICT (telegram_id) DO UPDATE
	    SET username = EXCLUDED.username
	RETURNING id, user_balance
	`
	return query
}

func GetUserBalanceQuery() string {
	const query = `SELECT user_balance
	FROM users
	WHERE id = $1`
	return query
}

func MergeCoinBalanceQuery() string {
	const query = `
	UPDATE users
	SET 
	    coins_merged = coins_merged + 1,
	    user_balance = user_balance + $2
	WHERE id = $1
	RETURNING user_balance, telegram_id
	`
	return query
}
func InsertUserActionQuery() string {
	const q = `
        INSERT INTO user_actions (user_id, telegram_id, action_type, details)
        VALUES ($1, $2, $3, $4)
    `
	return q
}

func GetUserByTelegramIDQuery() string {
	const query = `
        SELECT id, user_balance
        FROM users
        WHERE telegram_id = $1
    `
	return query
}

func CreateWithdrawRequestQuery() string {
	const q = `
INSERT INTO withdraw_requests (
    user_id,
    telegram_id,
    card_number,
    bank_name,
    amount,
    status
)
VALUES ($1, $2, $3, $4, $5, 'pending')
RETURNING id
`
	return q
}

// Последняя заявка пользователя (по времени)
func GetLastWithdrawRequestByUserQuery() string {
	const query = `
        SELECT id, amount, status, created_at, updated_at
        FROM withdraw_requests
        WHERE user_id = $1
        ORDER BY created_at DESC
        LIMIT 1
    `
	return query
}

func GetAdminByUsernameQuery() string {
	const q = `
        SELECT id, username, password_hash
        FROM admin_users
        WHERE username = $1
    `
	return q
}

// Список заявок по статусу (pending / approved / rejected)
func ListWithdrawRequestsByStatusQuery() string {
	const q = `
        SELECT 
            wr.id,
            wr.amount,
            wr.status,
            wr.created_at,
            wr.updated_at,
            wr.card_number,
            wr.bank_name,
            wr.telegram_id,
            u.id          AS user_id,
            u.username    AS user_username,
            u.user_balance,
            u.coins_merged
        FROM withdraw_requests wr
        JOIN users u ON u.id = wr.user_id
        WHERE wr.status = $1
        ORDER BY wr.created_at ASC
        LIMIT 100
    `
	return q
}

// Одна заявка + данные юзера
func GetWithdrawRequestDetailQuery() string {
	const q = `
        SELECT 
            wr.id,
            wr.amount,
            wr.status,
            wr.created_at,
            wr.updated_at,
            wr.card_number,
            wr.bank_name,
            wr.telegram_id,
            wr.processed_by,
            wr.processed_at,
            wr.reject_reason,
            u.id          AS user_id,
            u.username    AS user_username,
            u.user_balance,
            u.coins_merged
        FROM withdraw_requests wr
        JOIN users u ON u.id = wr.user_id
        WHERE wr.id = $1
        LIMIT 1
    `
	return q
}

// История действий пользователя (последние N, например 50)
func GetUserActionsByUserIDQuery() string {
	const q = `
		SELECT action_type, details, created_at
		FROM user_actions
		WHERE user_id = $1
		ORDER BY created_at DESC
	`
	return q
}

// Обновить статус заявки (approve / reject)
// Вариант: при approve ещё и списывать баланс (если хочешь, можно сделать отдельной функцией)
func UpdateWithdrawStatusQuery() string {
	const q = `
        UPDATE withdraw_requests
        SET 
            status = $2,
            processed_by = $3,
            processed_at = now(),
            reject_reason = $4,
            updated_at = now()
        WHERE id = $1
        RETURNING status, processed_at
    `
	return q
}

// Если хочешь списывать баланс при approve:
func DecreaseUserBalanceQuery() string {
	const q = `
        UPDATE users
        SET user_balance = user_balance - $2
        WHERE id = $1
        RETURNING user_balance
    `
	return q
}

func GetUserBalanceByTelegramIDQuery() string {
	const q = `
SELECT user_balance
FROM users
WHERE telegram_id = $1
`
	return q
}

// UUID пользователя по telegram_id
func GetUserIDByTelegramIDQuery() string {
	const q = `
SELECT id
FROM users
WHERE telegram_id = $1
`
	return q
}

func GetLastWithdrawRequestsByTelegramIDQuery() string {
	const q = `
		SELECT
		    id,
		    status,
		    amount::float8,
		    created_at,
		    updated_at
		FROM withdraw_requests
		WHERE telegram_id = $1
		ORDER BY created_at DESC
		LIMIT 5;
	`
	return q
}

func GetUserIDAndBalanceByTelegramIDQuery() string {
	return `
SELECT id, user_balance
FROM users
WHERE telegram_id = $1
`
}

func HasPendingWithdrawRequestByUserIDQuery() string {
	return `
SELECT EXISTS(
  SELECT 1
  FROM withdraw_requests
  WHERE user_id = $1 AND status = 'pending'
)
`
}

// status заявки: берём сначала pending, иначе последнюю по created_at
func GetLatestWithdrawStatusByTelegramIDQuery() string {
	return `
SELECT status, amount, to_char(created_at, 'YYYY-MM-DD HH24:MI:SS')
FROM withdraw_requests
WHERE telegram_id = $1
ORDER BY (status = 'pending') DESC, created_at DESC
LIMIT 1
`
}

func GetWithdrawForUpdateQuery() string {
	return `SELECT
    id,
    user_id,
    amount,
    status
FROM withdraw_requests
WHERE id = $1
FOR UPDATE;`
}
