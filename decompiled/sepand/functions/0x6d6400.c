// rea decompile_all
// name: main.(*flowQueue).remove
// address: 0x6d6400
// body: available
// range: 0x6d6400-0x6d6678 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___flowQueue__remove(main_flowQueue *q,int lane,main_packetFlow *flow)

{
  map_string__main_packetFlow m;
  uint uVar1;
  int iVar2;
  int extraout_RAX;
  int extraout_RAX_00;
  int extraout_RAX_01;
  int extraout_RAX_02;
  int *extraout_RAX_03;
  int *extraout_RAX_04;
  int *piVar3;
  main_flowQueue *extraout_RAX_05;
  int extraout_RCX;
  int extraout_RCX_00;
  int extraout_RCX_01;
  int extraout_RCX_02;
  int iVar4;
  int extraout_RCX_03;
  int extraout_RCX_04;
  main_packetFlow *extraout_RCX_05;
  int *extraout_RBX;
  int extraout_RBX_00;
  int *extraout_RBX_01;
  int *piVar5;
  int extraout_RBX_02;
  int iVar6;
  int extraout_RBX_03;
  int iVar7;
  int extraout_RBX_04;
  int extraout_RBX_05;
  undefined1 *unaff_RBP;
  undefined1 *puVar8;
  int extraout_RSI;
  int extraout_RSI_00;
  int extraout_RSI_01;
  int extraout_RSI_02;
  int extraout_RSI_03;
  int extraout_RSI_04;
  int *extraout_RDI;
  int *extraout_RDI_00;
  int *extraout_RDI_01;
  int *extraout_RDI_02;
  int extraout_RDI_03;
  int extraout_R8;
  int extraout_R8_00;
  int extraout_R8_01;
  int extraout_R8_02;
  int iVar9;
  int extraout_R8_03;
  int extraout_R9;
  int extraout_R9_00;
  int extraout_R9_01;
  int extraout_R9_02;
  int extraout_R9_03;
  int extraout_R10;
  int extraout_R10_00;
  int *extraout_R11;
  int *extraout_R11_00;
  int *extraout_R11_01;
  int *extraout_R11_02;
  int *extraout_R11_03;
  int *extraout_R11_04;
  int unaff_R14;
  int in_XMM15_Qa;
  int in_XMM15_Qb;
  
  do {
    puVar8 = unaff_RBP;
    if (*(undefined1 **)(unaff_R14 + 0x10) < register0x00000020) {
      puVar8 = (undefined1 *)((int)register0x00000020 + -8);
      *(undefined1 **)((int)register0x00000020 + -8) = unaff_RBP;
      *(main_flowQueue **)((int)register0x00000020 + 8) = q;
      *(int *)((int)register0x00000020 + 0x10) = lane;
      *(main_packetFlow **)((int)register0x00000020 + 0x18) = flow;
      m = q->flows[lane == 1];
      *(undefined8 *)((int)register0x00000020 + -0x30) = 0x6d6449;
      runtime_mapdelete_faststr
                ((internal_abi_MapType *)&DAT_00a6ab48,(internal_runtime_maps_Map *)m,
                 *(string *)((int)register0x00000020 + -0x28));
      uVar1 = *(uint *)((int)register0x00000020 + 0x10);
      if (uVar1 < 3) {
        iVar2 = uVar1 * 0x30;
        iVar4 = *(int *)((int)register0x00000020 + 8);
        iVar7 = *(int *)((int)register0x00000020 + 0x18);
        piVar3 = *(int **)(iVar7 + 0x48);
        if (piVar3[2] == iVar4 + iVar2 + 0x10) {
          piVar5 = (int *)piVar3[1];
          iVar6 = *piVar3;
          if (runtime_writeBarrier._0_4_ != 0) {
            *(undefined8 *)((int)register0x00000020 + -0x30) = 0x6d6499;
            runtime_gcWriteBarrier2();
            *extraout_R11 = extraout_R8;
            extraout_R11[1] = extraout_R9;
            iVar2 = extraout_RAX;
            iVar4 = extraout_RCX;
            piVar5 = extraout_RBX;
            iVar7 = extraout_RSI;
            piVar3 = extraout_RDI;
            iVar6 = extraout_R8;
          }
          *piVar5 = iVar6;
          iVar6 = *piVar3;
          iVar9 = piVar3[1];
          if (runtime_writeBarrier._0_4_ != 0) {
            iVar4 = piVar3[1];
            iVar7 = piVar3[2];
            *(undefined8 *)((int)register0x00000020 + -0x30) = 0x6d64cc;
            runtime_gcWriteBarrier5();
            *extraout_R11_00 = extraout_R8_00;
            extraout_R11_00[1] = extraout_R9_00;
            extraout_R11_00[2] = extraout_R10;
            extraout_R11_00[3] = iVar4;
            extraout_R11_00[4] = iVar7;
            iVar2 = extraout_RAX_00;
            iVar4 = extraout_RCX_00;
            iVar6 = extraout_RBX_00;
            iVar7 = extraout_RSI_00;
            piVar3 = extraout_RDI_00;
            iVar9 = extraout_R8_00;
          }
          *(int *)(iVar6 + 8) = iVar9;
          *piVar3 = in_XMM15_Qa;
          piVar3[1] = in_XMM15_Qb;
          piVar3[2] = 0;
          piVar3 = (int *)(iVar4 + 0x38 + iVar2);
          *piVar3 = *piVar3 + -1;
        }
        iVar2 = 0;
        if (uVar1 == 1) {
          iVar2 = 0x30;
        }
        piVar3 = *(int **)(iVar7 + 0x50);
        if (piVar3[2] == iVar4 + iVar2 + 0xa0) {
          piVar5 = (int *)piVar3[1];
          iVar6 = *piVar3;
          if (runtime_writeBarrier._0_4_ != 0) {
            *(undefined8 *)((int)register0x00000020 + -0x30) = 0x6d6545;
            runtime_gcWriteBarrier2();
            *extraout_R11_01 = extraout_R8_01;
            extraout_R11_01[1] = extraout_R9_01;
            iVar2 = extraout_RAX_01;
            iVar4 = extraout_RCX_01;
            piVar5 = extraout_RBX_01;
            iVar7 = extraout_RSI_01;
            piVar3 = extraout_RDI_01;
            iVar6 = extraout_R8_01;
          }
          *piVar5 = iVar6;
          iVar6 = *piVar3;
          iVar9 = piVar3[1];
          if (runtime_writeBarrier._0_4_ != 0) {
            iVar4 = piVar3[1];
            iVar7 = piVar3[2];
            *(undefined8 *)((int)register0x00000020 + -0x30) = 0x6d6579;
            runtime_gcWriteBarrier5();
            *extraout_R11_02 = extraout_R8_02;
            extraout_R11_02[1] = extraout_R9_02;
            extraout_R11_02[2] = extraout_R10_00;
            extraout_R11_02[3] = iVar4;
            extraout_R11_02[4] = iVar7;
            iVar2 = extraout_RAX_02;
            iVar4 = extraout_RCX_02;
            iVar6 = extraout_RBX_02;
            iVar7 = extraout_RSI_02;
            piVar3 = extraout_RDI_02;
            iVar9 = extraout_R8_02;
          }
          *(int *)(iVar6 + 8) = iVar9;
          *piVar3 = in_XMM15_Qa;
          piVar3[1] = in_XMM15_Qb;
          piVar3[2] = 0;
          piVar3 = (int *)(iVar4 + 200 + iVar2);
          *piVar3 = *piVar3 + -1;
        }
        piVar3 = *(int **)(iVar7 + 0x58);
        if (piVar3 != (int *)0x0) {
          if (uVar1 == 2) {
            iVar4 = iVar4 + 0x130;
          }
          else {
            iVar4 = iVar4 + 0x100;
          }
          if (piVar3[2] == iVar4) {
            piVar5 = (int *)piVar3[1];
            iVar7 = *piVar3;
            if (runtime_writeBarrier._0_4_ != 0) {
              *(undefined8 *)((int)register0x00000020 + -0x30) = 0x6d65ea;
              runtime_gcWriteBarrier2();
              *extraout_R11_03 = extraout_RBX_03;
              extraout_R11_03[1] = extraout_RSI_03;
              piVar3 = extraout_RAX_03;
              iVar4 = extraout_RCX_03;
              iVar7 = extraout_RBX_03;
            }
            *piVar5 = iVar7;
            iVar7 = *piVar3;
            iVar2 = piVar3[1];
            if (runtime_writeBarrier._0_4_ != 0) {
              *(undefined8 *)((int)register0x00000020 + -0x30) = 0x6d661a;
              runtime_gcWriteBarrier5();
              *extraout_R11_04 = extraout_RBX_04;
              extraout_R11_04[1] = extraout_RSI_04;
              extraout_R11_04[2] = extraout_RDI_03;
              extraout_R11_04[3] = extraout_R8_03;
              extraout_R11_04[4] = extraout_R9_03;
              piVar3 = extraout_RAX_04;
              iVar4 = extraout_RCX_04;
              iVar2 = extraout_RBX_04;
            }
            *(int *)(iVar7 + 8) = iVar2;
            *piVar3 = in_XMM15_Qa;
            piVar3[1] = in_XMM15_Qb;
            piVar3[2] = 0;
            *(int *)(iVar4 + 0x28) = *(int *)(iVar4 + 0x28) + -1;
          }
        }
        return;
      }
      *(undefined8 *)((int)register0x00000020 + -0x30) = 0x6d664c;
      runtime_panicBounds();
      register0x00000020 = (BADSPACEBASE *)((int)register0x00000020 + -0x28);
      q = extraout_RAX_05;
      flow = extraout_RCX_05;
      lane = extraout_RBX_05;
    }
    *(main_flowQueue **)((int)register0x00000020 + 8) = q;
    *(int *)((int)register0x00000020 + 0x10) = lane;
    *(main_packetFlow **)((int)register0x00000020 + 0x18) = flow;
    *(undefined8 *)((int)register0x00000020 + -8) = 0x6d6665;
    runtime_morestack_noctxt();
    q = *(main_flowQueue **)((int)register0x00000020 + 8);
    lane = *(int *)((int)register0x00000020 + 0x10);
    flow = *(main_packetFlow **)((int)register0x00000020 + 0x18);
    unaff_RBP = puVar8;
  } while( true );
}

