import { ComponentFixture, TestBed } from '@angular/core/testing';
import { HttpClientTestingModule } from '@angular/common/http/testing';
import { AllSharedLinks } from './all-shared-links';

describe('AllSharedLinks', () => {
  let component: AllSharedLinks;
  let fixture: ComponentFixture<AllSharedLinks>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [AllSharedLinks, HttpClientTestingModule]
    })
    .compileComponents();

    fixture = TestBed.createComponent(AllSharedLinks);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });

  it('should initialize with empty shared links', () => {
    expect(component.sharedLinks).toEqual([]);
  });

  it('should start with loading state', () => {
    expect(component.loading).toBe(true);
  });

  it('should have no error initially', () => {
    expect(component.error).toBeNull();
  });
}); 