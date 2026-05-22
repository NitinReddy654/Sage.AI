"use client"

import React from 'react';
import {
  Box,
  Container,
  Typography,
  Grid,
  Paper,
  Avatar,
  Divider,
  useTheme,
  Button
} from '@mui/material';
import {
  Code as CodeIcon,
  Security as SecurityIcon,
  Speed as SpeedIcon,
  Group as GroupIcon,
  Rocket as RocketIcon
} from '@mui/icons-material';
import Navigation from '../components/layout/Navigation';

const About = () => {
  const theme = useTheme();

  const features = [
    {
      icon: <CodeIcon sx={{ fontSize: 40 }} />,
      title: 'LLM-Native Analytics',
      description: 'Transforms natural-language questions into validated SQL over uploaded CSV datasets'
    },
    {
      icon: <SecurityIcon sx={{ fontSize: 40 }} />,
      title: 'Safe Query Pipeline',
      description: 'Uses read-only validation and controlled SQL execution to keep analysis predictable'
    },
    {
      icon: <SpeedIcon sx={{ fontSize: 40 }} />,
      title: 'Fast Local Execution',
      description: 'Runs generated SQL through an in-memory SQLite engine for responsive CSV analysis'
    }
  ];

  const team = [
    {
      name: 'Bommidi Nitin Reddy',
      role: 'Lead Backend Developer',
      image: 'https://i.pravatar.cc/150?img=2'
    },
    {
      name: 'Aakash Singh',
      role: 'Backend Developer',
      image: 'https://i.pravatar.cc/150?img=1'
    },
    {
      name: 'Sudiksha Rajavaram',
      role: 'Frontend Developer',
      image: 'https://i.pravatar.cc/150?img=3'
    },
    {
      name: 'Yash Kishore',
      role: 'Frontend Developer',
      image: 'https://i.pravatar.cc/150?img=4'
    }
  ];

  return (
    <>
      <Navigation />
      <Container maxWidth="lg" sx={{ py: 4 }}>
        {/* Hero Section */}
        <Box sx={{ textAlign: 'center', mb: 6 }}>
          <Typography variant="h2" gutterBottom>
            About Sage.AI
          </Typography>
          <Typography variant="h5" color="text.secondary" paragraph>
            Production-style natural-language analytics for CSV data.
          </Typography>
        </Box>

        {/* Mission Statement */}
        <Paper elevation={2} sx={{ p: 4, mb: 6 }}>
          <Box sx={{ display: 'flex', alignItems: 'center', mb: 3 }}>
            <RocketIcon sx={{ fontSize: 40, mr: 2, color: 'primary.main' }} />
            <Typography variant="h4">
            Our Mission
            </Typography>
          </Box>
          <Typography variant="body1" paragraph>
            Sage.AI makes data analysis accessible to users who know the question they want to ask
            but do not want to write SQL by hand.
          </Typography>
          <Typography variant="body1">
            The platform combines a React chat experience, a Go orchestration backend, and a Python
            LLM service to generate, validate, and execute SQL over uploaded CSV datasets.
          </Typography>
        </Paper>

        {/* Features */}
        <Box sx={{ mb: 6 }}>
          <Typography variant="h4" gutterBottom sx={{ textAlign: 'center', mb: 4 }}>
            Why Sage.AI?
          </Typography>
          <Grid container spacing={4}>
            {features.map((feature, index) => (
              <Grid item xs={12} md={4} key={index}>
                <Paper elevation={2} sx={{ p: 4, height: '100%', textAlign: 'center' }}>
                  <Box sx={{ color: 'primary.main', mb: 2 }}>
                    {feature.icon}
                  </Box>
                  <Typography variant="h6" gutterBottom>
                    {feature.title}
                  </Typography>
                  <Typography variant="body2" color="text.secondary">
                    {feature.description}
                  </Typography>
                </Paper>
              </Grid>
            ))}
          </Grid>
        </Box>

        {/* Team Section */}
        <Box sx={{ mb: 6 }}>
          <Typography variant="h4" gutterBottom sx={{ textAlign: 'center', mb: 4 }}>
            Meet Our Team
          </Typography>
          <Grid container spacing={4}>
            {team.map((member, index) => (
              <Grid item xs={12} sm={6} md={3} key={index}>
                <Paper elevation={2} sx={{ p: 3, textAlign: 'center' }}>
                  <Avatar
                    src={member.image}
                    alt={member.name}
                    sx={{ width: 120, height: 120, mx: 'auto', mb: 2 }}
                  />
                  <Typography variant="h6" gutterBottom>
                    {member.name}
                  </Typography>
                  <Typography variant="body2" color="text.secondary">
                    {member.role}
                  </Typography>
                </Paper>
              </Grid>
            ))}
          </Grid>
        </Box>

        {/* CTA Section */}
        <Paper 
          elevation={2} 
          sx={{ 
            p: 6, 
            textAlign: 'center',
            background: `linear-gradient(45deg, ${theme.palette.primary.main}, ${theme.palette.primary.dark})`,
            color: 'white'
          }}
        >
          <Typography variant="h4" gutterBottom>
            Ready to Analyze Your Data?
          </Typography>
          <Typography variant="body1" paragraph sx={{ mb: 4 }}>
            Upload a CSV, configure an LLM provider, and ask questions in plain English.
          </Typography>
          <Button 
            variant="contained" 
            color="secondary" 
            size="large"
            sx={{ 
              px: 4, 
              py: 1.5,
              fontSize: '1.1rem'
            }}
          >
            Get Started
          </Button>
        </Paper>
      </Container>
    </>
  );
};

export default About; 
