-- check info tabel
SELECT
    column_name,
    data_type,
    is_nullable,
    column_default
FROM information_schema.columns
WHERE table_name = 'users'  AND table_schema = 'public'
ORDER BY ordinal_position;

-- ==========================================
-- 1. USERS
-- ==========================================
SELECT * FROM users ORDER BY created_at;

-- ==========================================
-- 2. CATEGORIES
-- ==========================================
SELECT * FROM categories ORDER BY created_at;

-- ==========================================
-- 3. ROOMS
-- ==========================================
SELECT * FROM rooms ORDER BY room_number;

-- ==========================================
-- 4. PAYMENTS
-- ==========================================
SELECT * FROM payments ORDER BY created_at;

-- ==========================================
-- 5. CHECK_INS
-- ==========================================
SELECT * FROM check_ins ORDER BY created_at;

-- ==========================================
-- 6. CHECK_OUTS
-- ==========================================
SELECT * FROM check_outs ORDER BY created_at;