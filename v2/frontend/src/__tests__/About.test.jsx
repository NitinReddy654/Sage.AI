import React from 'react';
import { render, screen } from '@testing-library/react';
import { BrowserRouter } from 'react-router-dom';
import About from '../pages/About';
import '@testing-library/jest-dom';

// Mock the Navigation component
jest.mock('../components/layout/Navigation', () => () => <div data-testid="mock-navigation" />);

describe('About Page', () => {
  beforeEach(() => {
    render(
      <BrowserRouter>
        <About />
      </BrowserRouter>
    );
  });

  it('renders the navigation component', () => {
    expect(screen.getByTestId('mock-navigation')).toBeInTheDocument();
  });

  it('displays the main heading', () => {
    expect(screen.getByText('About Sage.AI')).toBeInTheDocument();
  });

  it('displays the mission statement', () => {
    expect(screen.getByText('Our Mission')).toBeInTheDocument();
    expect(screen.getByText(/data analysis accessible/i)).toBeInTheDocument();
  });

  it('displays all feature cards', () => {
    const features = [
      'LLM-Native Analytics',
      'Safe Query Pipeline',
      'Fast Local Execution'
    ];

    features.forEach(feature => {
      expect(screen.getByText(feature)).toBeInTheDocument();
    });
  });

  it('displays all team members', () => {
    const teamMembers = [
      'Bommidi Nitin Reddy',
      'Aakash Singh',
      'Sudiksha Rajavaram',
      'Yash Kishore'
    ];

    teamMembers.forEach(member => {
      expect(screen.getByText(member)).toBeInTheDocument();
    });
  });

  it('displays the call to action section', () => {
    expect(screen.getByText('Ready to Analyze Your Data?')).toBeInTheDocument();
    expect(screen.getByText('Get Started')).toBeInTheDocument();
  });

  it('renders all feature icons', () => {
    const icons = [
      'CodeIcon',
      'SecurityIcon',
      'SpeedIcon'
    ];

    icons.forEach(icon => {
      expect(screen.getByTestId(icon)).toBeInTheDocument();
    });
  });

  it('renders team member avatars', () => {
    const avatars = screen.getAllByRole('img');
    expect(avatars.length).toBe(4); // 4 team members
  });

  it('displays feature descriptions', () => {
    const descriptions = [
      /validated SQL/i,
      /read-only validation/i,
      /in-memory SQLite/i
    ];

    descriptions.forEach(description => {
      expect(screen.getByText(description)).toBeInTheDocument();
    });
  });


}); 
