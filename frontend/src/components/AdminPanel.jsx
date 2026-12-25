import { useState, useEffect } from 'react';
import { groupAPI, rootAPI, userAPI } from '../services/api';

const AdminPanel = () => {
    const [activeTab, setActiveTab] = useState('groups');
    const [groups, setGroups] = useState([]);
    const [allFiles, setAllFiles] = useState([]);
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState('');
    const [showCreateGroup, setShowCreateGroup] = useState(false);
    const [newGroupName, setNewGroupName] = useState('');
    const [newGroupDescription, setNewGroupDescription] = useState('');
    const [selectedGroupMembers, setSelectedGroupMembers] = useState(null);
    const [selectedGroupName, setSelectedGroupName] = useState('');
    const [availableUsers, setAvailableUsers] = useState([]);
    const [userSearchTerm, setUserSearchTerm] = useState('');
    const [selectedUsersToAdd, setSelectedUsersToAdd] = useState([]);

    useEffect(() => {
        if (activeTab === 'groups') {
            loadGroups();
        } else if (activeTab === 'files') {
            loadAllFiles();
        }
    }, [activeTab]);

    const loadGroups = async () => {
        try {
            setLoading(true);
            setError('');
            const data = await groupAPI.listGroups();
            setGroups(data.groups || []);
        } catch (err) {
            setError(err.message || 'Failed to load groups');
        } finally {
            setLoading(false);
        }
    };

    const loadAllFiles = async () => {
        try {
            setLoading(true);
            setError('');
            const data = await rootAPI.getAllFiles();
            setAllFiles(data.files || []);
        } catch (err) {
            setError(err.message || 'Failed to load files');
        } finally {
            setLoading(false);
        }
    };

    const handleCreateGroup = async () => {
        if (!newGroupName.trim()) {
            setError('Group name is required');
            return;
        }

        try {
            setLoading(true);
            setError('');
            await groupAPI.createGroup(newGroupName, newGroupDescription);
            setNewGroupName('');
            setNewGroupDescription('');
            setShowCreateGroup(false);
            loadGroups();
        } catch (err) {
            setError(err.message || 'Failed to create group');
        } finally {
            setLoading(false);
        }
    };

    const handleDeleteGroup = async (groupName) => {
        if (!confirm('Are you sure you want to delete this group?')) return;

        try {
            setError('');
            await groupAPI.deleteGroup(groupName);
            loadGroups();
        } catch (err) {
            setError(err.message || 'Failed to delete group');
        }
    };

    const handleViewMembers = async (groupName) => {
        try {
            const data = await groupAPI.getMembers(groupName);
            setSelectedGroupMembers(data);
            setSelectedGroupName(groupName);
            // Load available users
            const usersData = await userAPI.listUsers();
            const usersList = Array.isArray(usersData) ? usersData : (usersData?.users || []);
            setAvailableUsers(usersList);
            setUserSearchTerm('');
            setSelectedUsersToAdd([]);
        } catch (err) {
            setError(err.message || 'Failed to load members');
        }
    };

    const handleAddMembers = async () => {
        if (selectedUsersToAdd.length === 0) {
            setError('Please select at least one user');
            return;
        }

        try {
            setError('');
            // Add all selected users
            for (const username of selectedUsersToAdd) {
                await groupAPI.addMember(selectedGroupName, username);
            }
            setSelectedUsersToAdd([]);
            setUserSearchTerm('');
            // Reload members
            const data = await groupAPI.getMembers(selectedGroupName);
            setSelectedGroupMembers(data);
        } catch (err) {
            setError(err.message || 'Failed to add member');
        }
    };

    const toggleUserSelection = (username) => {
        if (selectedUsersToAdd.includes(username)) {
            setSelectedUsersToAdd(selectedUsersToAdd.filter(u => u !== username));
        } else {
            setSelectedUsersToAdd([...selectedUsersToAdd, username]);
        }
    };

    const handleRemoveMember = async (username) => {
        if (!confirm(`Remove ${username} from this group?`)) return;

        try {
            setError('');
            await groupAPI.removeMember(selectedGroupName, username);
            // Reload members
            const data = await groupAPI.getMembers(selectedGroupName);
            setSelectedGroupMembers(data);
        } catch (err) {
            setError(err.message || 'Failed to remove member');
        }
    };

    return (
        <div style={{ marginBottom: '3rem' }}>
            <h2 style={{ marginBottom: '1.5rem', fontSize: '1.75rem' }}>Admin Panel</h2>

            <div style={{ display: 'flex', gap: '1rem', marginBottom: '2rem', borderBottom: '1px solid var(--border)' }}>
                <button
                    onClick={() => setActiveTab('groups')}
                    style={{
                        padding: '0.75rem 1.5rem',
                        borderBottom: activeTab === 'groups' ? '2px solid var(--primary)' : 'none',
                        background: 'transparent',
                        cursor: 'pointer',
                        color: activeTab === 'groups' ? 'var(--primary)' : 'var(--text-secondary)',
                        fontWeight: activeTab === 'groups' ? '600' : '400'
                    }}
                >
                    Group Management
                </button>
                <button
                    onClick={() => setActiveTab('files')}
                    style={{
                        padding: '0.75rem 1.5rem',
                        borderBottom: activeTab === 'files' ? '2px solid var(--primary)' : 'none',
                        background: 'transparent',
                        cursor: 'pointer',
                        color: activeTab === 'files' ? 'var(--primary)' : 'var(--text-secondary)',
                        fontWeight: activeTab === 'files' ? '600' : '400'
                    }}
                >
                    Global Files
                </button>
            </div>

            {error && <div className="alert alert-error" style={{ marginBottom: '1.5rem' }}>{error}</div>}

            {/* Groups Tab */}
            {activeTab === 'groups' && (
                <div>
                    <button
                        onClick={() => setShowCreateGroup(!showCreateGroup)}
                        className="btn btn-primary"
                        style={{ marginBottom: '1.5rem' }}
                    >
                        {showCreateGroup ? 'Cancel' : '+ Create Group'}
                    </button>

                    {showCreateGroup && (
                        <div className="card" style={{ marginBottom: '2rem' }}>
                            <div className="form-group">
                                <label className="form-label">Group Name</label>
                                <input
                                    type="text"
                                    className="input"
                                    value={newGroupName}
                                    onChange={(e) => setNewGroupName(e.target.value)}
                                    placeholder="e.g., Engineering Team"
                                    disabled={loading}
                                />
                            </div>

                            <div className="form-group">
                                <label className="form-label">Description (optional)</label>
                                <input
                                    type="text"
                                    className="input"
                                    value={newGroupDescription}
                                    onChange={(e) => setNewGroupDescription(e.target.value)}
                                    placeholder="Group description"
                                    disabled={loading}
                                />
                            </div>

                            <button
                                onClick={handleCreateGroup}
                                className="btn btn-primary"
                                disabled={loading}
                            >
                                {loading ? 'Creating...' : 'Create Group'}
                            </button>
                        </div>
                    )}

                    {loading && <div>Loading groups...</div>}

                    <div style={{ display: 'grid', gap: '1rem' }}>
                        {groups.map(group => (
                            <div key={group.id} className="card">
                                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'start' }}>
                                    <div>
                                        <h3 style={{ marginBottom: '0.5rem' }}>{group.name}</h3>
                                        {group.description && (
                                            <p style={{ color: 'var(--text-secondary)', marginBottom: '0.5rem' }}>
                                                {group.description}
                                            </p>
                                        )}
                                        <p style={{ color: 'var(--text-secondary)', fontSize: '0.9rem' }}>
                                            {group.member_count || 0} members
                                        </p>
                                    </div>
                                    <div style={{ display: 'flex', gap: '0.5rem' }}>
                                        <button
                                            onClick={() => handleViewMembers(group.name)}
                                            className="btn btn-secondary"
                                            style={{ fontSize: '0.85rem' }}
                                        >
                                            Members
                                        </button>
                                        <button
                                            onClick={() => handleDeleteGroup(group.name)}
                                            className="btn btn-secondary"
                                            style={{ fontSize: '0.85rem', color: 'var(--error)' }}
                                        >
                                            Delete
                                        </button>
                                    </div>
                                </div>
                            </div>
                        ))}
                    </div>

                    {selectedGroupMembers && (
                        <div
                            style={{
                                position: 'fixed',
                                inset: 0,
                                background: 'rgba(0, 0, 0, 0.5)',
                                display: 'flex',
                                alignItems: 'center',
                                justifyContent: 'center',
                                zIndex: 1000
                            }}
                            onClick={() => {
                                setSelectedGroupMembers(null);
                                setSelectedGroupName('');
                                setAvailableUsers([]);
                                setUserSearchTerm('');
                                setSelectedUsersToAdd([]);
                            }}
                        >
                            <div
                                className="card"
                                style={{ maxWidth: '500px', width: '90%', padding: '2rem', maxHeight: '80vh', overflowY: 'auto' }}
                                onClick={(e) => e.stopPropagation()}
                            >
                                <h3 style={{ marginBottom: '1.5rem' }}>Group Members - {selectedGroupName}</h3>
                                
                                {/* Add Member Section */}
                                <div style={{ marginBottom: '2rem', padding: '1rem', background: 'var(--surface-light)', borderRadius: '0.5rem' }}>
                                    <h4 style={{ marginBottom: '1rem', fontSize: '1rem' }}>Add Members</h4>
                                    
                                    <input
                                        type="text"
                                        className="input"
                                        placeholder="Search users..."
                                        value={userSearchTerm}
                                        onChange={(e) => setUserSearchTerm(e.target.value)}
                                        style={{ marginBottom: '0.75rem' }}
                                    />
                                    
                                    <div style={{
                                        maxHeight: '200px',
                                        overflowY: 'auto',
                                        border: '1px solid var(--border)',
                                        borderRadius: '0.5rem',
                                        padding: '0.5rem',
                                        marginBottom: '0.75rem'
                                    }}>
                                        {availableUsers
                                            .filter(user => 
                                                !selectedGroupMembers.members?.includes(user.username) &&
                                                user.username.toLowerCase().includes(userSearchTerm.toLowerCase())
                                            )
                                            .map(user => (
                                                <label
                                                    key={user.username}
                                                    style={{
                                                        display: 'flex',
                                                        alignItems: 'center',
                                                        padding: '0.5rem',
                                                        cursor: 'pointer',
                                                        borderRadius: '0.25rem',
                                                        transition: 'background 0.2s',
                                                        background: selectedUsersToAdd.includes(user.username) ? 'var(--primary-light)' : 'transparent'
                                                    }}
                                                    onMouseEnter={(e) => e.currentTarget.style.background = selectedUsersToAdd.includes(user.username) ? 'var(--primary-light)' : 'var(--surface)'
                                                    }
                                                    onMouseLeave={(e) => e.currentTarget.style.background = selectedUsersToAdd.includes(user.username) ? 'var(--primary-light)' : 'transparent'
                                                    }
                                                >
                                                    <input
                                                        type="checkbox"
                                                        checked={selectedUsersToAdd.includes(user.username)}
                                                        onChange={() => toggleUserSelection(user.username)}
                                                        style={{ marginRight: '0.5rem', cursor: 'pointer' }}
                                                    />
                                                    <span>{user.username}</span>
                                                </label>
                                            ))
                                        }
                                        {availableUsers.filter(user => 
                                            !selectedGroupMembers.members?.includes(user.username) &&
                                            user.username.toLowerCase().includes(userSearchTerm.toLowerCase())
                                        ).length === 0 && (
                                            <div style={{ padding: '1rem', textAlign: 'center', color: 'var(--text-secondary)' }}>
                                                {userSearchTerm ? 'No matching users found' : 'All users are already members'}
                                            </div>
                                        )}
                                    </div>
                                    
                                    <button
                                        onClick={handleAddMembers}
                                        className="btn btn-primary"
                                        disabled={selectedUsersToAdd.length === 0}
                                        style={{ width: '100%', fontSize: '0.85rem' }}
                                    >
                                        Add {selectedUsersToAdd.length > 0 ? `(${selectedUsersToAdd.length})` : ''} Selected
                                    </button>
                                </div>

                                {/* Members List */}
                                <div style={{ marginBottom: '1.5rem' }}>
                                    <h4 style={{ marginBottom: '1rem', fontSize: '1rem' }}>Current Members ({selectedGroupMembers.members?.length || 0})</h4>
                                    <div style={{ display: 'grid', gap: '0.5rem', maxHeight: '300px', overflowY: 'auto' }}>
                                        {selectedGroupMembers.members?.length === 0 ? (
                                            <div style={{ padding: '1rem', textAlign: 'center', color: 'var(--text-secondary)' }}>
                                                No members in this group
                                            </div>
                                        ) : (
                                            selectedGroupMembers.members?.map(member => (
                                                <div
                                                    key={member}
                                                    style={{
                                                        padding: '0.75rem',
                                                        background: 'var(--surface-light)',
                                                        borderRadius: '0.5rem',
                                                        display: 'flex',
                                                        justifyContent: 'space-between',
                                                        alignItems: 'center'
                                                    }}
                                                >
                                                    <span>{member}</span>
                                                    <button
                                                        onClick={() => handleRemoveMember(member)}
                                                        className="btn btn-secondary"
                                                        style={{ fontSize: '0.75rem', padding: '0.25rem 0.5rem', color: 'var(--error)' }}
                                                    >
                                                        Remove
                                                    </button>
                                                </div>
                                            ))
                                        )}
                                    </div>
                                </div>

                                <button
                                    onClick={() => {
                                        setSelectedGroupMembers(null);
                                        setSelectedGroupName('');
                                        setAvailableUsers([]);
                                        setUserSearchTerm('');
                                        setSelectedUsersToAdd([]);
                                    }}
                                    className="btn btn-secondary"
                                >
                                    Close
                                </button>
                            </div>
                        </div>
                    )}
                </div>
            )}

            {/* Files Tab */}
            {activeTab === 'files' && (
                <div>
                    {loading && <div>Loading files...</div>}

                    <div style={{ overflowX: 'auto' }}>
                        <table style={{ width: '100%', borderCollapse: 'collapse' }}>
                            <thead>
                                <tr style={{ borderBottom: '1px solid var(--border)' }}>
                                    <th style={{ padding: '1rem', textAlign: 'left' }}>Filename</th>
                                    <th style={{ padding: '1rem', textAlign: 'left' }}>Uploader</th>
                                    <th style={{ padding: '1rem', textAlign: 'left' }}>Created</th>
                                    <th style={{ padding: '1rem', textAlign: 'left' }}>Actions</th>
                                </tr>
                            </thead>
                            <tbody>
                                {allFiles.map(file => (
                                    <tr key={file.file_id} style={{ borderBottom: '1px solid var(--border)' }}>
                                        <td style={{ padding: '1rem' }}>{file.filename}</td>
                                        <td style={{ padding: '1rem' }}>{file.uploader}</td>
                                        <td style={{ padding: '1rem' }}>
                                            {new Date(file.created_at).toLocaleDateString()}
                                        </td>
                                        <td style={{ padding: '1rem' }}>
                                            <button
                                                className="btn btn-secondary"
                                                style={{ fontSize: '0.85rem' }}
                                            >
                                                Audit
                                            </button>
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                </div>
            )}
        </div>
    );
};

export default AdminPanel;
