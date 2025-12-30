// MongoDB initialization script
db = db.getSiblingDB('chatapp');

// Create collections
db.createCollection('users');
db.createCollection('rooms');
db.createCollection('messages');
db.createCollection('sessions');

// Create indexes for better performance
db.users.createIndex({ "email": 1 }, { unique: true });
db.users.createIndex({ "username": 1 }, { unique: true });
db.users.createIndex({ "is_online": 1 });

db.rooms.createIndex({ "created_by": 1 });
db.rooms.createIndex({ "participants.user_id": 1 });
db.rooms.createIndex({ "created_at": -1 });

db.messages.createIndex({ "room_id": 1, "timestamp": -1 });
db.messages.createIndex({ "sender_id": 1 });
db.messages.createIndex({ "timestamp": -1 });

db.sessions.createIndex({ "user_id": 1 });
db.sessions.createIndex({ "socket_id": 1 }, { unique: true });
db.sessions.createIndex({ "last_activity": 1 });

print('Database initialized successfully!');