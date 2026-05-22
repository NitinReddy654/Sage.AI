import React, { useState, useEffect } from "react";
import { 
  Box, 
  Container, 
  Typography, 
  Paper, 
  Avatar, 
  Button, 
  Grid, 
  Divider,
  Card,
  CardContent,
  CardHeader,
  List,
  ListItem,
  ListItemText,
  ListItemAvatar,
  ListItemSecondaryAction,
  IconButton,
  TextField,
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  FormControl,
  InputLabel,
  Select,
  MenuItem,
  Switch,
  FormControlLabel,
  Chip,
  CircularProgress,
  Alert
} from "@mui/material";
import {
  Person as PersonIcon,
  Edit as EditIcon,
  Save as SaveIcon,
  Add as AddIcon,
  Delete as DeleteIcon,
  Key as KeyIcon,
  Check as CheckIcon
} from "@mui/icons-material";
import { useAuth } from "../components/auth/AuthContext";
import { getUserProfile, updateUserProfile, getAPIKeys, saveAPIKey, deleteAPIKey, setDefaultAPIKey } from "../utils/api";

const Profile = () => {
  const { user } = useAuth();
  const [profile, setProfile] = useState(null);
  const [loading, setLoading] = useState(true);
  const [saveLoading, setSaveLoading] = useState(false);
  const [editMode, setEditMode] = useState(false);
  const [name, setName] = useState("");
  const [apiKeys, setApiKeys] = useState([]);
  const [keyDialogOpen, setKeyDialogOpen] = useState(false);
  const [error, setError] = useState("");
  const [newKeyData, setNewKeyData] = useState({
    provider: "gemini",
    apiKey: "",
    name: "",
    isDefault: false
  });

  // Load profile data
  useEffect(() => {
    const loadProfile = async () => {
      try {
        setLoading(true);
        setError("");
        const profileData = await getUserProfile();
        
        // Use the real email from auth context instead of the test email
        if (user && user.email) {
          profileData.email = user.email;
        }
        
        // Use the real name from auth context if available
        if (user && user.name && user.name !== "Demo User" && profileData.name === "Demo User") {
          profileData.name = user.name;
        }
        
        setProfile(profileData);
        setName(profileData.name || "");
        
        // Load API keys
        try {
          const keys = await getAPIKeys();
          setApiKeys(keys || []);
        } catch (keyError) {
          console.error("Error loading API keys:", keyError);
          // Don't fail the whole profile load if API keys fail
          setApiKeys([]);
        }
      } catch (error) {
        console.error("Error loading profile:", error);
        setError("Failed to load profile data. Please refresh the page.");
      } finally {
        setLoading(false);
      }
    };
    
    loadProfile();
  }, [user]);

  const handleSaveProfile = async () => {
    if (!name.trim()) {
      return; // Don't save empty names
    }
    
    try {
      setSaveLoading(true);
      setError("");
      
      // Call the updateUserProfile API with proper data structure
      const response = await fetch("/api/profile", {
        method: "PUT",
        headers: {
          "Content-Type": "application/json",
        },
        credentials: "include",
        body: JSON.stringify({ 
          name,
          profilePicUrl: profile?.profilePicUrl || "" 
        }),
      });

      if (!response.ok) {
        throw new Error("Failed to update profile");
      }

      const updatedProfile = await response.json();
      
      setProfile(prev => ({
        ...prev,
        name: updatedProfile.name || name
      }));
      
      setEditMode(false);
    } catch (error) {
      console.error("Error updating profile:", error);
      setError("Failed to update profile. Please try again.");
    } finally {
      setSaveLoading(false);
    }
  };

  const handleSaveAPIKey = async () => {
    try {
      setLoading(true);
      const newKey = await saveAPIKey(newKeyData);
      setApiKeys(prev => [...prev, newKey]);
      setKeyDialogOpen(false);
      setNewKeyData({
        provider: "gemini",
        apiKey: "",
        name: "",
        isDefault: false
      });
    } catch (error) {
      console.error("Error saving API key:", error);
    } finally {
      setLoading(false);
    }
  };

  const handleDeleteKey = async (keyId) => {
    try {
      await deleteAPIKey(keyId);
      setApiKeys(prev => prev.filter(key => key.id !== keyId));
    } catch (error) {
      console.error("Error deleting API key:", error);
    }
  };

  const handleSetDefaultKey = async (keyId) => {
    try {
      await setDefaultAPIKey(keyId);
      setApiKeys(prev => prev.map(key => ({
        ...key,
        isDefault: key.id === keyId
      })));
    } catch (error) {
      console.error("Error setting default API key:", error);
    }
  };

  if (loading && !profile) {
    return (
      <Box sx={{ 
        display: "flex", 
        justifyContent: "center", 
        alignItems: "center", 
        height: "100vh",
        flexDirection: "column"
      }}>
        <CircularProgress size={60} thickness={4} sx={{ mb: 2 }} />
        <Typography>Loading profile...</Typography>
      </Box>
    );
  }

  // Set a default avatar URL that includes the user's name
  const avatarUrl = profile?.profilePicUrl || 
  `https://ui-avatars.com/api/?name=${encodeURIComponent(
    user?.name || profile?.name || "Demo User"
  )}&background=5865F2&color=fff&size=256`;

  return (
    <Container maxWidth="lg" sx={{ py: 5 }}>
      <Grid container spacing={3}>
        {/* Profile Header */}
        <Grid item xs={12}>
          <Paper
            sx={{
              p: 3,
              display: "flex",
              flexDirection: { xs: "column", md: "row" },
              alignItems: { xs: "center", md: "flex-start" },
              gap: 3,
              borderRadius: 2,
              boxShadow: 2
            }}
          >
            <Avatar
              src={avatarUrl}
              sx={{ width: 120, height: 120, bgcolor: "primary.main" }}
            >
              {!avatarUrl && (profile?.name?.[0] || <PersonIcon fontSize="large" />)}
            </Avatar>
            
            <Box sx={{ flex: 1 }}>
              {error && (
                <Alert severity="error" sx={{ mb: 2 }}>
                  {error}
                </Alert>
              )}
              
              {editMode ? (
                <Box sx={{ mb: 2 }}>
                  <TextField
                    label="Name"
                    value={name}
                    onChange={(e) => setName(e.target.value)}
                    fullWidth
                    sx={{ mb: 2 }}
                  />
                  <Box sx={{ display: 'flex', gap: 1 }}>
                    <Button
                      variant="contained"
                      startIcon={saveLoading ? <CircularProgress size={20} /> : <SaveIcon />}
                      onClick={handleSaveProfile}
                      disabled={saveLoading || !name.trim()}
                    >
                      {saveLoading ? "Saving..." : "Save"}
                    </Button>
                    <Button
                      variant="outlined"
                      onClick={() => {
                        setEditMode(false);
                        setName(profile?.name || "");
                        setError("");
                      }}
                      disabled={saveLoading}
                    >
                      Cancel
                    </Button>
                  </Box>
                </Box>
              ) : (
                <Box sx={{ mb: 2, display: 'flex', justifyContent: 'space-between' }}>
                  <Typography variant="h4" gutterBottom>
                    {profile?.name || (user?.name || "User")}
                  </Typography>
                  <Button
                    variant="outlined"
                    startIcon={<EditIcon />}
                    onClick={() => setEditMode(true)}
                  >
                    Edit Profile
                  </Button>
                </Box>
              )}
              
              <Typography variant="body1" color="text.secondary" gutterBottom>
                {/* Always display the real email from auth context if available */}
                {user?.email || profile?.email || "No email"}
              </Typography>
              
              <Box sx={{ display: 'flex', alignItems: 'center', flexWrap: 'wrap', gap: 1, mt: 1 }}>
                <Chip 
                  label={`Plan: ${profile?.plan || "Free"}`} 
                  color="primary" 
                  variant="outlined" 
                />
                <Chip 
                  label={`Member since ${new Date(profile?.createdAt || new Date()).toLocaleDateString()}`} 
                  variant="outlined" 
                />
              </Box>
            </Box>
          </Paper>
        </Grid>
        
        {/* Stats Cards */}
        <Grid item xs={12} md={4}>
          <Card sx={{ height: '100%' }}>
            <CardHeader title="Chats" />
            <CardContent>
              <Typography variant="h3" align="center">
                {profile?.stats?.totalChats || 0}
              </Typography>
              <Typography variant="body2" color="text.secondary" align="center">
                Total chat sessions
              </Typography>
            </CardContent>
          </Card>
        </Grid>
        
        <Grid item xs={12} md={4}>
          <Card sx={{ height: '100%' }}>
            <CardHeader title="Queries" />
            <CardContent>
              <Typography variant="h3" align="center">
                {profile?.stats?.totalQueries || 0}
              </Typography>
              <Typography variant="body2" color="text.secondary" align="center">
                Total queries processed
              </Typography>
            </CardContent>
          </Card>
        </Grid>
        
        <Grid item xs={12} md={4}>
          <Card sx={{ height: '100%' }}>
            <CardHeader title="API Credentials" />
            <CardContent>
              <Typography variant="h3" align="center">
                {apiKeys.length}
              </Typography>
              <Typography variant="body2" color="text.secondary" align="center">
                Saved API credentials
              </Typography>
            </CardContent>
          </Card>
        </Grid>
        
        {/* API Keys Management */}
        <Grid item xs={12}>
          <Card>
            <CardHeader 
              title="LLM API Keys" 
              action={
                <Button 
                  variant="contained" 
                  startIcon={<AddIcon />}
                  onClick={() => setKeyDialogOpen(true)}
                >
                  Add Key
                </Button>
              }
            />
            <CardContent>
              <List>
                {apiKeys.length === 0 ? (
                  <ListItem>
                    <ListItemText 
                      primary="No API keys saved"
                      secondary="Add an API key to use with your chats"
                    />
                  </ListItem>
                ) : (
                  apiKeys.map((key) => (
                    <ListItem key={key.id} divider>
                      <ListItemAvatar>
                        <Avatar sx={{ bgcolor: 'primary.main' }}>
                          <KeyIcon />
                        </Avatar>
                      </ListItemAvatar>
                      <ListItemText
                        primary={
                          <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
                            {key.name}
                            {key.isDefault && (
                              <Chip
                                label="Default"
                                color="primary"
                                size="small"
                              />
                            )}
                          </Box>
                        }
                        secondary={
                          <Box>
                            <Typography variant="body2">
                              Provider: {key.provider}
                            </Typography>
                            <Typography variant="body2">
                              Key: {key.maskedKey}
                            </Typography>
                            <Typography variant="caption" display="block">
                              Last used: {new Date(key.lastUsed || new Date()).toLocaleDateString()}
                            </Typography>
                          </Box>
                        }
                      />
                      <ListItemSecondaryAction>
                        {!key.isDefault && (
                          <IconButton edge="end" onClick={() => handleSetDefaultKey(key.id)} title="Set as default">
                            <CheckIcon />
                          </IconButton>
                        )}
                        <IconButton edge="end" onClick={() => handleDeleteKey(key.id)} title="Delete key">
                          <DeleteIcon />
                        </IconButton>
                      </ListItemSecondaryAction>
                    </ListItem>
                  ))
                )}
              </List>
            </CardContent>
          </Card>
        </Grid>
      </Grid>
      
      {/* API Key Dialog */}
      <Dialog open={keyDialogOpen} onClose={() => setKeyDialogOpen(false)}>
        <DialogTitle>Add API Key</DialogTitle>
        <DialogContent>
          <Box sx={{ mt: 2 }}>
            <TextField
              label="Key Name"
              value={newKeyData.name}
              onChange={(e) => setNewKeyData({ ...newKeyData, name: e.target.value })}
              fullWidth
              sx={{ mb: 2 }}
            />
            
            <FormControl fullWidth sx={{ mb: 2 }}>
              <InputLabel>Provider</InputLabel>
              <Select
                value={newKeyData.provider}
                onChange={(e) => setNewKeyData({ ...newKeyData, provider: e.target.value })}
                label="Provider"
              >
                <MenuItem value="gemini">Google Gemini</MenuItem>
                <MenuItem value="openai">OpenAI</MenuItem>
                <MenuItem value="anthropic">Anthropic Claude</MenuItem>
                <MenuItem value="mistral">Mistral</MenuItem>
              </Select>
            </FormControl>
            
            <TextField
              label="API Key"
              value={newKeyData.apiKey}
              onChange={(e) => setNewKeyData({ ...newKeyData, apiKey: e.target.value })}
              fullWidth
              type="password"
              sx={{ mb: 2 }}
            />
            
            <FormControlLabel
              control={
                <Switch
                  checked={newKeyData.isDefault}
                  onChange={(e) => setNewKeyData({ ...newKeyData, isDefault: e.target.checked })}
                />
              }
              label="Set as default"
            />
          </Box>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setKeyDialogOpen(false)}>Cancel</Button>
          <Button 
            onClick={handleSaveAPIKey}
            variant="contained"
            disabled={!newKeyData.apiKey || !newKeyData.name}
          >
            Save
          </Button>
        </DialogActions>
      </Dialog>
    </Container>
  );
};

export default Profile;
