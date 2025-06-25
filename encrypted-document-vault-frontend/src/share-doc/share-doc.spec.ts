import { ComponentFixture, TestBed } from '@angular/core/testing';

import { ShareDoc } from './share-doc';

describe('ShareDoc', () => {
  let component: ShareDoc;
  let fixture: ComponentFixture<ShareDoc>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [ShareDoc]
    })
    .compileComponents();

    fixture = TestBed.createComponent(ShareDoc);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });
});
