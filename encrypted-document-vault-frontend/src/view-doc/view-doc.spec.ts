import { ComponentFixture, TestBed } from '@angular/core/testing';

import { ViewDoc } from './view-doc';

describe('ViewDoc', () => {
  let component: ViewDoc;
  let fixture: ComponentFixture<ViewDoc>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [ViewDoc]
    })
    .compileComponents();

    fixture = TestBed.createComponent(ViewDoc);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });
});
