import { Renderer2 } from '@angular/core';
import { MatTableResponsiveDirective } from '../directives/mat-table-responsive.directive';

describe('MatTableResponsiveDirective', () => {
  it('should create an instance', () => {
    const elementRef = { nativeElement: {} as HTMLElement };
    const directive = new MatTableResponsiveDirective(
      elementRef as any,
      null as unknown as Renderer2,
    );
    expect(directive).toBeTruthy();
  });

  it('merkt sich das Ziel-Element', () => {
    const native = document.createElement('table');
    const directive = new MatTableResponsiveDirective(
      { nativeElement: native } as any,
      null as unknown as Renderer2,
    );
    // ngAfterViewInit beobachtet das Tabellen-Element ohne Fehler
    expect(() => directive.ngAfterViewInit()).not.toThrow();
    directive.ngOnDestroy();
  });
});
