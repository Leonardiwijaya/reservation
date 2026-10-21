
CREATE TABLE rooms (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    room_type_id UUID NOT NULL,
    room_number VARCHAR(20) NOT NULL UNIQUE,
    name VARCHAR(100),
    description TEXT,
    price_per_night NUMERIC(12, 2) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'available',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_rooms_room_type
        FOREIGN KEY (room_type_id)
        REFERENCES room_types(id)
        ON DELETE RESTRICT,

    CONSTRAINT chk_rooms_price
        CHECK (price_per_night >= 0),

    CONSTRAINT chk_rooms_status
        CHECK (status IN ('available', 'maintenance', 'inactive'))
);

CREATE INDEX idx_rooms_room_type_id
    ON rooms(room_type_id);
