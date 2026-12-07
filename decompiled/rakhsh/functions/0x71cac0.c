// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.runSessionWithIngress.func12
// address: 0x71cac0
// body: available
// range: 0x71cac0-0x71ce04 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a646f8 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/session.go:351
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.runSessionWithIngress.func12() ???
   Golang signature [params_missing, return_info_missing, closure]: func(.context, ???) ??? */

void pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel_runSessionWithIngress_func12
               (struct___F_uintptr__X0_context_Context__X1_chan_tunnel_packet__X2__tunnel_Stats__X3__kcp_UDPSession__
                *_context)

{
  int *piVar1;
  Done *pDVar2;
  code *pcVar3;
  undefined8 uVar4;
  void *self;
  <_chan_struct___ prVar5;
  time_Duration tVar6;
  ushort *puVar7;
  undefined8 extraout_RAX;
  int iVar8;
  time_Location *extraout_RCX;
  undefined8 extraout_RCX_00;
  uint len;
  undefined8 extraout_RBX;
  undefined8 extraout_RBX_00;
  undefined1 *puVar9;
  undefined1 *unaff_RBP;
  undefined1 *puVar10;
  context_Context_itab *pcVar11;
  int iVar12;
  uintptr uVar13;
  undefined8 uVar14;
  __uint8 _Var15;
  time_Time tVar16;
  multireturn_int_bool_ mVar17;
  time_Time tVar18;
  
  uVar13 = 0;
  uVar14 = 0;
code_r0x0071cac0:
  puVar9 = (undefined1 *)register0x00000020;
  puVar10 = unaff_RBP;
  if (CURRENT_G.stackguard0 < (undefined1 *)((int)register0x00000020 + -0x100)) {
    puVar10 = (undefined1 *)((int)register0x00000020 + -8);
    *(undefined1 **)((int)register0x00000020 + -8) = unaff_RBP;
    puVar9 = (undefined1 *)((int)register0x00000020 + -0x180);
    *(pxcloud_next_internal_tunnel_Stats **)((int)register0x00000020 + -0xf8) = _context->X2;
    *(kcp_UDPSession **)((int)register0x00000020 + -0xa8) = _context->X3;
    pcVar11 = (_context->X0).tab;
    *(context_Context_itab **)((int)register0x00000020 + -0x140) = pcVar11;
    self = (_context->X0).data;
    *(void **)((int)register0x00000020 + -0x90) = self;
    *(chan_tunnel_packet *)((int)register0x00000020 + -0xf0) = _context->X1;
    do {
      pDVar2 = pcVar11->Done;
      *(undefined8 *)((int)register0x00000020 + -0x188) = 0x71cb2b;
      prVar5 = (*pDVar2)(self);
      *(uintptr *)((int)register0x00000020 + -0x48) = uVar13;
      *(undefined8 *)((int)register0x00000020 + -0x40) = uVar14;
      *(uintptr *)((int)register0x00000020 + -0x38) = uVar13;
      *(undefined8 *)((int)register0x00000020 + -0x30) = uVar14;
      *(uintptr *)((int)register0x00000020 + -0x28) = uVar13;
      *(undefined8 *)((int)register0x00000020 + -0x20) = uVar14;
      *(uintptr *)((int)register0x00000020 + -0x18) = uVar13;
      *(undefined8 *)((int)register0x00000020 + -0x10) = uVar14;
      *(uintptr *)((int)register0x00000020 + -0x80) = uVar13;
      *(undefined8 *)((int)register0x00000020 + -0x78) = uVar14;
      *(uintptr *)((int)register0x00000020 + -0x70) = uVar13;
      *(undefined8 *)((int)register0x00000020 + -0x68) = uVar14;
      *(<_chan_struct___ *)((int)register0x00000020 + -0x70) = prVar5;
      *(undefined8 *)((int)register0x00000020 + -0x80) =
           *(undefined8 *)((int)register0x00000020 + -0xf0);
      *(uintptr **)((int)register0x00000020 + -0x78) = (uintptr *)((int)register0x00000020 + -0x48);
      *(undefined8 *)((int)register0x00000020 + -0x188) = 0x71cb98;
      mVar17 = runtime::runtime_selectgo
                         ((runtime_scase *)((int)register0x00000020 + -0x80),
                          (uint16 *)((int)register0x00000020 + -0x150),(uintptr *)0x0,0,2,true);
      if (mVar17.~r0 != 0) {
        pcVar3 = *(code **)(*(int *)((int)register0x00000020 + -0x140) + 0x28);
        *(undefined8 *)((int)register0x00000020 + -0x188) = 0x71cde9;
        (*pcVar3)(*(undefined8 *)((int)register0x00000020 + -0x90),mVar17.~r1);
        return;
      }
      _context = (struct___F_uintptr__X0_context_Context__X1_chan_tunnel_packet__X2__tunnel_Stats__X3__kcp_UDPSession__
                  *)((int)register0x00000020 + -0xe8);
      uVar4 = *(undefined8 *)((int)register0x00000020 + -0x40);
      _context->F = *(uintptr *)((int)register0x00000020 + -0x48);
      *(undefined8 *)((int)register0x00000020 + -0xe0) = uVar4;
      *(undefined8 *)((int)register0x00000020 + -0xd8) =
           *(undefined8 *)((int)register0x00000020 + -0x38);
      *(undefined8 *)((int)register0x00000020 + -0xd0) =
           *(undefined8 *)((int)register0x00000020 + -0x30);
      *(undefined8 *)((int)register0x00000020 + -200) =
           *(undefined8 *)((int)register0x00000020 + -0x28);
      *(undefined8 *)((int)register0x00000020 + -0xc0) =
           *(undefined8 *)((int)register0x00000020 + -0x20);
      *(undefined8 *)((int)register0x00000020 + -0xb8) =
           *(undefined8 *)((int)register0x00000020 + -0x18);
      *(undefined8 *)((int)register0x00000020 + -0xb0) =
           *(undefined8 *)((int)register0x00000020 + -0x10);
      *(undefined8 *)((int)register0x00000020 + -0x188) = 0x71cbfc;
      tVar6 = time::time_Since(*(time_Time *)((int)register0x00000020 + -0xd0));
      if (tVar6 < 0xee6b281) {
        iVar8 = *(int *)((int)register0x00000020 + -0xe0);
        len = iVar8 + 2;
        *(uint *)((int)register0x00000020 + -0x120) = len;
        if (len < 0x21) {
          _context = (struct___F_uintptr__X0_context_Context__X1_chan_tunnel_packet__X2__tunnel_Stats__X3__kcp_UDPSession__
                      *)((int)register0x00000020 + -0x118);
          _context->F = uVar13;
          *(undefined8 *)((int)register0x00000020 + -0x110) = uVar14;
          *(uintptr *)((int)register0x00000020 + -0x108) = uVar13;
          *(undefined8 *)((int)register0x00000020 + -0x100) = uVar14;
          puVar7 = (ushort *)((int)register0x00000020 + -0x118);
        }
        else {
          *(int *)((int)register0x00000020 + -0x128) = iVar8;
          *(undefined8 *)((int)register0x00000020 + -0x188) = 0x71cc71;
          _Var15 = runtime::runtime_makeslice(&uint8___Uint8_type,len,len);
          puVar7 = (ushort *)_Var15.array;
          iVar8 = *(int *)((int)register0x00000020 + -0x128);
          len = *(uint *)((int)register0x00000020 + -0x120);
        }
        if (len < 2) goto LAB_0071cdf2;
        *(ushort **)((int)register0x00000020 + -0xa0) = puVar7;
        iVar12 = (uint)((dword)(-iVar8 >> 0x3f) & 2) + (int)puVar7;
        *puVar7 = (ushort)*(undefined8 *)((int)register0x00000020 + -0xe0) << 8 |
                  (ushort)*(undefined8 *)((int)register0x00000020 + -0xe0) >> 8;
        if (*(int *)((int)register0x00000020 + -0xe0) < iVar8) {
          iVar8 = *(int *)((int)register0x00000020 + -0xe0);
        }
        if (*(int *)((int)register0x00000020 + -0xe8) != iVar12) {
          *(undefined8 *)((int)register0x00000020 + -0x188) = 0x71ccd8;
          runtime::runtime_memmove(iVar12,*(int *)((int)register0x00000020 + -0xe8),iVar8);
        }
        *(undefined8 *)((int)register0x00000020 + -0x188) = 0x71ccdd;
        tVar16 = time::time_Now();
        *(undefined8 *)((int)register0x00000020 + -0x188) = 0x71cce7;
        time::time_Time_Add(tVar16);
        *(undefined8 *)((int)register0x00000020 + -0x188) = 0x71ccfd;
        tVar18.ext = extraout_RBX;
        tVar18.wall = extraout_RAX;
        tVar18.loc = extraout_RCX;
        github.com/xtaci/kcp-go/v5::github_com_xtaci_kcp_go_v5___UDPSession__SetWriteDeadline
                  (*(kcp_UDPSession **)((int)register0x00000020 + -0xa8),tVar18);
        *(undefined8 *)((int)register0x00000020 + -0x188) = 0x71cd05;
        tVar16 = time::time_Now();
        *(uint64 *)((int)register0x00000020 + -0x130) = tVar16.wall;
        *(int64 *)((int)register0x00000020 + -0x138) = tVar16.ext;
        *(time_Location **)((int)register0x00000020 + -0x88) = tVar16.loc;
        *(undefined8 *)((int)register0x00000020 + -0x58) =
             *(undefined8 *)((int)register0x00000020 + -0x120);
        *(undefined8 *)((int)register0x00000020 + -0x50) =
             *(undefined8 *)((int)register0x00000020 + -0x120);
        *(undefined8 *)((int)register0x00000020 + -0x60) =
             *(undefined8 *)((int)register0x00000020 + -0xa0);
        *(undefined8 *)((int)register0x00000020 + -0x188) = 0x71cd5a;
        github.com/xtaci/kcp-go/v5::github_com_xtaci_kcp_go_v5___UDPSession__WriteBuffers
                  (*(kcp_UDPSession **)((int)register0x00000020 + -0xa8));
        *(undefined8 *)((int)register0x00000020 + -0x148) = extraout_RBX_00;
        *(undefined8 *)((int)register0x00000020 + -0x98) = extraout_RCX_00;
        *(undefined8 *)((int)register0x00000020 + -0x188) = 0x71cd7e;
        tVar16.ext = *(undefined8 *)((int)register0x00000020 + -0x138);
        tVar16.wall = *(undefined8 *)((int)register0x00000020 + -0x130);
        tVar16.loc = *(time_Location **)((int)register0x00000020 + -0x88);
        time::time_Since(tVar16);
        *(undefined8 *)((int)register0x00000020 + -0x188) = 0x71cd9b;
        pxcloud_next_internal_tunnel___Stats__recordReliableWrite
                  (*(pxcloud_next_internal_tunnel_Stats **)((int)register0x00000020 + -0xf8));
        if (*(int *)((int)register0x00000020 + -0x148) != 0) {
          return;
        }
        LOCK();
        *(int *)(*(int *)((int)register0x00000020 + -0xf8) + 0x2c8) =
             *(int *)(*(int *)((int)register0x00000020 + -0xf8) + 0x2c8) + 1;
        UNLOCK();
      }
      else {
        iVar8 = *(int *)((int)register0x00000020 + -0xf8);
        LOCK();
        piVar1 = (int *)(iVar8 + 0x2d0);
        *piVar1 = *piVar1 + 1;
        UNLOCK();
        LOCK();
        piVar1 = (int *)(iVar8 + 0x58);
        *piVar1 = *piVar1 + 1;
        UNLOCK();
      }
      self = *(void **)((int)register0x00000020 + -0x90);
      pcVar11 = *(context_Context_itab **)((int)register0x00000020 + -0x140);
    } while( true );
  }
  goto LAB_0071cdf8;
LAB_0071cdf2:
  *(undefined8 *)((int)register0x00000020 + -0x188) = 0x71cdf7;
  runtime::runtime_panicBounds();
LAB_0071cdf8:
  *(undefined8 *)(puVar9 + -8) = 0x71cdfd;
  runtime::runtime_morestack();
  register0x00000020 = (BADSPACEBASE *)puVar9;
  unaff_RBP = puVar10;
  goto code_r0x0071cac0;
}

