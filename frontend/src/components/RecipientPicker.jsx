import { useState, useEffect } from 'react';
import { userAPI, groupAPI } from '../services/api';

const RecipientPicker = ({ selected, onChange }) => {
    const [users, setUsers] = useState([]);
    const [groups, setGroups] = useState([]);
    const [loading, setLoading] = useState(true);
    const [search, setSearch] = useState('');
    const [activeTab, setActiveTab] = useState('users');

    useEffect(() => {
        loadData();
    }, []);

    const loadData = async () => {
        setLoading(true);
        
        // Load users and groups independently to avoid one failure affecting the other
        try {
            const usersData = await userAPI.listUsers();
            console.log('Raw usersData:', usersData);
            const usersList = Array.isArray(usersData) ? usersData : (usersData?.users || []);
            console.log('Processed usersList:', usersList);
            setUsers(usersList);
        } catch (error) {
            console.error('Failed to load users:', error);
            setUsers([]);
        }

        try {
            const groupsData = await groupAPI.listGroups();
            console.log('Raw groupsData:', groupsData);
            const groupsList = Array.isArray(groupsData) ? groupsData : (groupsData?.groups || []);
            console.log('Processed groupsList:', groupsList);
            setGroups(groupsList);
        } catch (error) {
            console.error('Failed to load groups:', error);
            setGroups([]);
        }

        setLoading(false);
    };

    const toggleRecipient = (identifier) => {
        if (selected.includes(identifier)) {
            onChange(selected.filter(u => u !== identifier));
        } else {
            onChange([...selected, identifier]);
        }
    };

    const filteredUsers = users.filter(u =>
        u.username.toLowerCase().includes(search.toLowerCase())
    );

    const filteredGroups = groups.filter(g =>
        g.name.toLowerCase().includes(search.toLowerCase())
    );

    return (
        <div>
            <label className="form-label">Select Recipients</label>

            <input
                type="text"
                className="input"
                placeholder="Search users and groups..."
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                style={{ marginBottom: '1rem' }}
            />

            <div style={{ display: 'flex', gap: '1rem', marginBottom: '1rem', borderBottom: '1px solid var(--border)' }}>
                <button
                    onClick={() => setActiveTab('users')}
                    style={{
                        padding: '0.5rem 1rem',
                        background: 'transparent',
                        border: 'none',
                        cursor: 'pointer',
                        borderBottom: activeTab === 'users' ? '2px solid var(--primary)' : 'none',
                        color: activeTab === 'users' ? 'var(--primary)' : 'var(--text-secondary)',
                        fontWeight: activeTab === 'users' ? '600' : '400'
                    }}
                >
                    Users
                </button>
                <button
                    onClick={() => setActiveTab('groups')}
                    style={{
                        padding: '0.5rem 1rem',
                        background: 'transparent',
                        border: 'none',
                        cursor: 'pointer',
                        borderBottom: activeTab === 'groups' ? '2px solid var(--primary)' : 'none',
                        color: activeTab === 'groups' ? 'var(--primary)' : 'var(--text-secondary)',
                        fontWeight: activeTab === 'groups' ? '600' : '400'
                    }}
                >
                    Groups
                </button>
            </div>

            {loading ? (
                <div style={{ textAlign: 'center', padding: '2rem' }}>
                    <div className="spinner" style={{ margin: '0 auto' }}></div>
                </div>
            ) : (
                <div style={{
                    maxHeight: '300px',
                    overflowY: 'auto',
                    border: '1px solid var(--border)',
                    borderRadius: '0.5rem',
                    padding: '0.5rem'
                }}>
                    {activeTab === 'users' ? (
                        <>
                            {filteredUsers.length === 0 ? (
                                <div style={{ padding: '1rem', textAlign: 'center', color: 'var(--text-secondary)' }}>
                                    No users found
                                </div>
                            ) : (
                                filteredUsers.map(user => (
                                    <div
                                        key={user.username}
                                        onClick={() => toggleRecipient(user.username)}
                                        style={{
                                            padding: '0.75rem',
                                            cursor: 'pointer',
                                            borderRadius: '0.5rem',
                                            marginBottom: '0.5rem',
                                            background: selected.includes(user.username) ? 'var(--primary)' : 'var(--surface-light)',
                                            transition: 'all 0.2s'
                                        }}
                                    >
                                        <div style={{ fontWeight: '500' }}>{user.username}</div>
                                        <div style={{ fontSize: '0.75rem', color: 'var(--text-secondary)', marginTop: '0.25rem' }}>
                                            {user.public_key_fingerprint}
                                        </div>
                                    </div>
                                ))
                            )}
                        </>
                    ) : (
                        <>
                            {filteredGroups.length === 0 ? (
                                <div style={{ padding: '1rem', textAlign: 'center', color: 'var(--text-secondary)' }}>
                                    No groups found
                                </div>
                            ) : (
                                filteredGroups.map(group => (
                                    <div
                                        key={group.id}
                                        onClick={() => toggleRecipient(`group:${group.name}`)}
                                        style={{
                                            padding: '0.75rem',
                                            cursor: 'pointer',
                                            borderRadius: '0.5rem',
                                            marginBottom: '0.5rem',
                                            background: selected.includes(`group:${group.name}`) ? 'var(--primary)' : 'var(--surface-light)',
                                            transition: 'all 0.2s'
                                        }}
                                    >
                                        <div style={{ fontWeight: '500' }}>👥 {group.name}</div>
                                        {group.description && (
                                            <div style={{ fontSize: '0.75rem', color: 'var(--text-secondary)', marginTop: '0.25rem' }}>
                                                {group.description}
                                            </div>
                                        )}
                                        <div style={{ fontSize: '0.75rem', color: 'var(--text-secondary)', marginTop: '0.25rem' }}>
                                            {group.member_count || 0} members
                                        </div>
                                    </div>
                                ))
                            )}
                        </>
                    )}
                </div>
            )}

            <p style={{ marginTop: '0.75rem', fontSize: '0.85rem', color: 'var(--text-secondary)' }}>
                {selected.length} recipient{selected.length !== 1 ? 's' : ''} selected
            </p>
        </div>
    );
};

export default RecipientPicker;
