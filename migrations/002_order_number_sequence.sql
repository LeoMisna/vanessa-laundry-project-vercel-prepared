CREATE TABLE IF NOT EXISTS order_sequences (
    order_date DATE NOT NULL PRIMARY KEY,
    last_sequence INT NOT NULL
) ENGINE=InnoDB;

INSERT INTO order_sequences(order_date, last_sequence)
SELECT tgl_masuk, MAX(CAST(SUBSTRING_INDEX(no_order, '-', -1) AS UNSIGNED))
FROM laundry_order
WHERE no_order REGEXP '^VL-[0-9]{6}-[0-9]{3}$'
GROUP BY tgl_masuk
ON DUPLICATE KEY UPDATE last_sequence = GREATEST(last_sequence, VALUES(last_sequence));
